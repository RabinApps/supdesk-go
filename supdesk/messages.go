package supdesk

import (
	"context"
	"net/http"
)

// ThreadStatus is the status of a message thread.
type ThreadStatus string

const (
	ThreadStatusOpen   ThreadStatus = "open"
	ThreadStatusClosed ThreadStatus = "closed"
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
	ID        string        `json:"id"`
	Sender    MessageSender `json:"sender"`
	MemberID  *string       `json:"member_id"`
	Body      string        `json:"body"`
	Via       string        `json:"via"`
	CreatedAt string        `json:"created_at"`
}

// Thread is a support conversation.
type Thread struct {
	ID        string       `json:"id"`
	EndUserID string       `json:"end_user_id"`
	Subject   string       `json:"subject"`
	Status    ThreadStatus `json:"status"`
	CreatedAt string       `json:"created_at"`
}

// ThreadWithMessages is a thread fetched by id, which includes its messages.
type ThreadWithMessages struct {
	Thread
	Messages []Message `json:"messages"`
}

// ThreadListParams are the query parameters for GET /messages.
type ThreadListParams struct {
	PaginationParams
	Status *ThreadStatus `url:"status,omitempty"`
}

// ThreadCreateParams are the parameters for POST /messages — opens a thread
// with its initial message.
type ThreadCreateParams struct {
	Email   string `json:"email"`
	Name    string `json:"name,omitempty"`
	Subject string `json:"subject,omitempty"`
	Body    string `json:"body,omitempty"`
	Locale  Locale `json:"locale,omitempty"`
}

// ThreadUpdateParams are the parameters for PATCH /messages/:threadId.
type ThreadUpdateParams struct {
	Status  *ThreadStatus `json:"status,omitempty"`
	Subject *string       `json:"subject,omitempty"`
}

// MessageCreateParams are the parameters for POST /messages/:threadId/messages.
type MessageCreateParams struct {
	Body   string         `json:"body"`
	Sender *MessageSender `json:"sender,omitempty"`
	Locale Locale         `json:"locale,omitempty"`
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

// Create opens POST /messages with its initial message. Requires a paid plan.
func (r *MessagesResource) Create(ctx context.Context, params ThreadCreateParams, opts ...CallOption) (*ThreadWithMessages, error) {
	var out ThreadWithMessages
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /messages/:threadId. Requires a paid plan.
func (r *MessagesResource) Update(ctx context.Context, threadID string, params ThreadUpdateParams, opts ...CallOption) (*ThreadWithMessages, error) {
	var out ThreadWithMessages
	if err := r.client.unwrap(ctx, http.MethodPatch, "/messages/"+encodePathSegment(threadID), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /messages/:threadId. Requires a paid plan.
func (r *MessagesResource) Delete(ctx context.Context, threadID string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/messages/"+encodePathSegment(threadID), nil, opts...)
}

// AddMessage appends POST /messages/:threadId/messages — a reply to a thread.
// Requires a paid plan.
func (r *MessagesResource) AddMessage(ctx context.Context, threadID string, params MessageCreateParams, opts ...CallOption) (*Message, error) {
	var out Message
	if err := r.client.unwrap(ctx, http.MethodPost, "/messages/"+encodePathSegment(threadID)+"/messages", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
