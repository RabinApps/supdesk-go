package supdesk

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/rabinapps/supdesk-go/supdesk/internal/query"
)

// FeedEventType is the kind of an entry in the project's change feed. Webhook
// deliveries use EventType instead.
type FeedEventType string

// Every change feed event SupDesk documents.
const (
	FeedEventThreadCreated   FeedEventType = "thread.created"
	FeedEventThreadUpdated   FeedEventType = "thread.updated"
	FeedEventThreadReopened  FeedEventType = "thread.reopened"
	FeedEventThreadDeleted   FeedEventType = "thread.deleted"
	FeedEventThreadClaimed   FeedEventType = "thread.claimed"
	FeedEventThreadReleased  FeedEventType = "thread.released"
	FeedEventThreadHandedOff FeedEventType = "thread.handed_off"
	FeedEventMessageCreated  FeedEventType = "message.created"
	FeedEventNoteCreated     FeedEventType = "note.created"
	FeedEventPostUpdated     FeedEventType = "post.updated"
	FeedEventPostDeleted     FeedEventType = "post.deleted"
)

// FeedEvent is one entry in the project's change feed.
type FeedEvent struct {
	// ID increases with every event and doubles as the feed's cursor.
	ID   int64         `json:"id"`
	Type FeedEventType `json:"type"`
	// ResourceType is "thread", "message" or "post".
	ResourceType string `json:"resource_type"`
	ResourceID   string `json:"resource_id"`
	// ActorName is the agent key that caused it, nil otherwise.
	ActorName *string         `json:"actor_name"`
	Data      json.RawMessage `json:"data"`
	CreatedAt string          `json:"created_at"`
}

// EventListParams are the query parameters for GET /events.
type EventListParams struct {
	// After returns events after this id. Nil starts from the oldest kept event.
	After *int64         `url:"after,omitempty"`
	Type  *FeedEventType `url:"type,omitempty"`
	// Limit defaults to 25, at most 100.
	Limit *int `url:"limit,omitempty"`
}

// EventPagination is the cursor metadata of an EventList.
type EventPagination struct {
	Limit   int  `json:"limit"`
	HasMore bool `json:"has_more"`
	// NextCursor is the After to use next time. Store it even when Data is empty.
	NextCursor int64 `json:"next_cursor"`
}

// EventList is one page of the change feed, oldest event first.
type EventList struct {
	Data       []FeedEvent     `json:"data"`
	Pagination EventPagination `json:"pagination"`
}

// EventsResource wraps the /events endpoint.
type EventsResource struct {
	client *Client
}

// List fetches GET /events — what changed in the project. It does not auto-page:
// store Pagination.NextCursor and pass it as After next time. Events are kept for
// 90 days.
func (r *EventsResource) List(ctx context.Context, params EventListParams, opts ...CallOption) (*EventList, error) {
	var out EventList
	if err := r.client.do(ctx, http.MethodGet, "/events", query.ToQuery(params), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
