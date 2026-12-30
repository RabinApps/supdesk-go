package supdesk

import (
	"context"
	"net/http"

	"github.com/rabinapps/supdesk-go/supdesk/internal/query"
)

// ThreadStatus is the status of a message thread.
//
// A customer message reopens a closed thread; a wont_fix thread stays closed.
// Setting wont_fix, or changing the status of a wont_fix thread, needs a key
// with the admin scope.
type ThreadStatus string

const (
	ThreadStatusOpen    ThreadStatus = "open"
	ThreadStatusClosed  ThreadStatus = "closed"
	ThreadStatusWontFix ThreadStatus = "wont_fix"
)

// ThreadPriority is how urgent a thread is.
type ThreadPriority string

const (
	ThreadPriorityLow    ThreadPriority = "low"
	ThreadPriorityNormal ThreadPriority = "normal"
	ThreadPriorityHigh   ThreadPriority = "high"
	ThreadPriorityUrgent ThreadPriority = "urgent"
)

// MessageSender is who sent a message in a thread.
type MessageSender string

const (
	MessageSenderEndUser MessageSender = "end_user"
	MessageSenderMember  MessageSender = "member"
	MessageSenderSystem  MessageSender = "system"
)

// Message is one message within a thread.
type Message struct {
	ID       string        `json:"id"`
	Sender   MessageSender `json:"sender"`
	MemberID *string       `json:"member_id"`
	Body     string        `json:"body"`
	Via      string        `json:"via"`
	// AgentName is the agent key that wrote it, nil otherwise.
	AgentName *string `json:"agent_name"`
	CreatedAt string  `json:"created_at"`
}

// Thread is a support conversation.
type Thread struct {
	ID        string       `json:"id"`
	EndUserID string       `json:"end_user_id"`
	Subject   string       `json:"subject"`
	Status    ThreadStatus `json:"status"`
	CreatedAt string       `json:"created_at"`
	// UpdatedAt is the last change. Pass it to WithIfMatch to update only if
	// nothing changed since.
	UpdatedAt string `json:"updated_at"`
	// ModerationStatus is the spam verdict from the portal or contact form.
	// Threads made through the API are not assessed.
	ModerationStatus ModerationStatus `json:"moderation_status"`
	Priority         ThreadPriority   `json:"priority"`
	// ExternalID is your own id, when you created the thread with one.
	ExternalID *string `json:"external_id"`
	// ClaimedByKeyID is the API key holding the claim, nil when unclaimed.
	ClaimedByKeyID *string `json:"claimed_by_key_id"`
	ClaimedAt      *string `json:"claimed_at"`
}

// ThreadWithMessages is a thread fetched by id, which includes its messages.
type ThreadWithMessages struct {
	Thread
	Messages []Message `json:"messages"`
}

// ThreadListParams are the query parameters for GET /messages.
type ThreadListParams struct {
	PaginationParams
	Status   *ThreadStatus   `url:"status,omitempty"`
	Priority *ThreadPriority `url:"priority,omitempty"`
	// Claimed selects unclaimed threads when false, claimed ones when true.
	Claimed    *bool   `url:"claimed,omitempty"`
	ExternalID *string `url:"external_id,omitempty"`
	// UpdatedAfter is an ISO 8601 timestamp.
	UpdatedAfter *string `url:"updated_after,omitempty"`
	// Sort is "created_at" (default) or "updated_at".
	Sort *string `url:"sort,omitempty"`
	// Order is "desc" (default) or "asc".
	Order *string `url:"order,omitempty"`
}

// ThreadCreateParams are the parameters for POST /messages — opens a thread
// with its initial message.
type ThreadCreateParams struct {
	Email   string `json:"email"`
	Name    string `json:"name,omitempty"`
	Subject string `json:"subject,omitempty"`
	// Body is the first message. Required when Sender is MessageSenderEndUser.
	Body   string `json:"body,omitempty"`
	Locale Locale `json:"locale,omitempty"`
	// Sender is who wrote Body. MessageSenderMember (the default) is your team
	// reaching out, and emails the customer. MessageSenderEndUser is the
	// customer's own words passed on by your form, and notifies your team.
	Sender MessageSender `json:"sender,omitempty"`
	// Priority defaults to ThreadPriorityNormal.
	Priority ThreadPriority `json:"priority,omitempty"`
	// ExternalID is your own id, unique per project, at most 200 characters.
	// Creating again with the same id returns the existing thread and notifies
	// nobody.
	ExternalID string `json:"external_id,omitempty"`
	// Notify set to false records the thread without notifying anyone.
	Notify *bool `json:"notify,omitempty"`
}

// ThreadUpdateParams are the parameters for PATCH /messages/:threadId.
type ThreadUpdateParams struct {
	Status *ThreadStatus `json:"status,omitempty"`
	// Subject is cleared by a pointer to "".
	Subject  *string         `json:"subject,omitempty"`
	Priority *ThreadPriority `json:"priority,omitempty"`
}

// MessageCreateParams are the parameters for POST /messages/:threadId/messages.
type MessageCreateParams struct {
	Body   string         `json:"body"`
	Sender *MessageSender `json:"sender,omitempty"`
	Locale Locale         `json:"locale,omitempty"`
	// Notify set to false records the message without notifying anyone.
	Notify *bool `json:"notify,omitempty"`
}

// ThreadNote is an internal note: your team and other API keys can read it, the
// customer never can.
type ThreadNote struct {
	ID       string `json:"id"`
	ThreadID string `json:"thread_id"`
	Body     string `json:"body"`
	// AgentName is the agent key that wrote it, nil for an unnamed key.
	AgentName *string `json:"agent_name"`
	CreatedAt string  `json:"created_at"`
}

// ThreadNoteList is one page of notes. The first page holds the newest; each
// page is oldest first.
type ThreadNoteList struct {
	Data []ThreadNote `json:"data"`
	// NextCursor is the Cursor of the next-older page, nil when there is none.
	NextCursor *string `json:"next_cursor"`
}

// ThreadNoteListParams are the query parameters for GET
// /messages/:threadId/notes.
type ThreadNoteListParams struct {
	// Limit defaults to 100 and is capped at 200 by the API.
	Limit  *int    `url:"limit,omitempty"`
	Cursor *string `url:"cursor,omitempty"`
}

// ThreadNoteCreateParams are the parameters for POST /messages/:threadId/notes.
type ThreadNoteCreateParams struct {
	// Body is at most 5,000 characters.
	Body string `json:"body"`
}

// ThreadClaimParams are the parameters for claiming or releasing a thread.
type ThreadClaimParams struct {
	// Force acts on a claim another key holds. Needs the admin scope.
	Force bool `json:"force,omitempty"`
}

// ThreadHandoffParams are the parameters for POST /messages/:threadId/handoff.
type ThreadHandoffParams struct {
	// Note is what the next person or agent needs to know, at most 5,000
	// characters.
	Note string `json:"note"`
	// To is who should pick it up. Informational, at most 80 characters.
	To string `json:"to,omitempty"`
}

// ThreadHandoff is the released thread and the note left on it.
type ThreadHandoff struct {
	Thread Thread     `json:"thread"`
	Note   ThreadNote `json:"note"`
}

// MessagesResource wraps the /messages endpoints. A thread is the
// conversation; AddMessage appends a reply to one.
type MessagesResource struct {
	client *Client
}

// List fetches GET /messages — auto-paging over threads.
func (r *MessagesResource) List(ctx context.Context, params ThreadListParams, opts ...CallOption) (*Page[Thread], error) {
	return listPage[Thread](r.client, ctx, "/messages", params, opts...)
}

// Get fetches GET /messages/:threadId — includes the thread's messages.
func (r *MessagesResource) Get(ctx context.Context, threadID string, opts ...CallOption) (*ThreadWithMessages, error) {
	var out ThreadWithMessages
	if err := r.client.unwrap(ctx, http.MethodGet, "/messages/"+encodePathSegment(threadID), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create opens POST /messages with its initial message.
func (r *MessagesResource) Create(ctx context.Context, params ThreadCreateParams, opts ...CallOption) (*ThreadWithMessages, error) {
	var out ThreadWithMessages
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /messages/:threadId, returning the thread without its
// messages. Pass WithIfMatch to avoid overwriting someone else's change.
func (r *MessagesResource) Update(ctx context.Context, threadID string, params ThreadUpdateParams, opts ...CallOption) (*Thread, error) {
	var out Thread
	if err := r.client.unwrap(ctx, http.MethodPatch, "/messages/"+encodePathSegment(threadID), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /messages/:threadId.
func (r *MessagesResource) Delete(ctx context.Context, threadID string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/messages/"+encodePathSegment(threadID), nil, opts...)
}

// AddMessage appends POST /messages/:threadId/messages — a reply to a thread.
func (r *MessagesResource) AddMessage(ctx context.Context, threadID string, params MessageCreateParams, opts ...CallOption) (*Message, error) {
	var out Message
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages/"+encodePathSegment(threadID)+"/messages", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Claim posts POST /messages/:threadId/claim — takes ownership of a thread.
//
// Returns an *APIError with CodeConflict if another key holds it. Claiming a
// thread you already hold succeeds, which is also how a claim is kept alive:
// one not refreshed for 60 minutes can be taken by anyone.
func (r *MessagesResource) Claim(ctx context.Context, threadID string, params ThreadClaimParams, opts ...CallOption) (*Thread, error) {
	var out Thread
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages/"+encodePathSegment(threadID)+"/claim", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Release posts POST /messages/:threadId/release — gives up a claim.
func (r *MessagesResource) Release(ctx context.Context, threadID string, params ThreadClaimParams, opts ...CallOption) (*Thread, error) {
	var out Thread
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages/"+encodePathSegment(threadID)+"/release", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Handoff posts POST /messages/:threadId/handoff — releases a claim and leaves a
// note in one step.
func (r *MessagesResource) Handoff(ctx context.Context, threadID string, params ThreadHandoffParams, opts ...CallOption) (*ThreadHandoff, error) {
	var out ThreadHandoff
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages/"+encodePathSegment(threadID)+"/handoff", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListNotes fetches GET /messages/:threadId/notes — notes left through the API,
// newest page first. Notes a teammate wrote in the console are not included.
func (r *MessagesResource) ListNotes(ctx context.Context, threadID string, params ThreadNoteListParams, opts ...CallOption) (*ThreadNoteList, error) {
	var out ThreadNoteList
	if err := r.client.do(ctx, http.MethodGet, "/messages/"+encodePathSegment(threadID)+"/notes", query.ToQuery(params), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// AddNote posts POST /messages/:threadId/notes — never shown to the customer.
func (r *MessagesResource) AddNote(ctx context.Context, threadID string, params ThreadNoteCreateParams, opts ...CallOption) (*ThreadNote, error) {
	var out ThreadNote
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages/"+encodePathSegment(threadID)+"/notes", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
