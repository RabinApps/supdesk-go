package supdesk

import (
	"context"
	"net/http"
)

// FeedbackType is the type of a feedback item.
type FeedbackType string

const FeedbackTypeFeedback FeedbackType = "feedback"

// Feedback is a general product feedback item, separate from bug/feature
// submissions.
type Feedback struct {
	ID               string           `json:"id"`
	Type             FeedbackType     `json:"type"`
	Title            string           `json:"title"`
	Body             string           `json:"body"`
	Status           PostStatus       `json:"status"`
	IsPrivate        bool             `json:"is_private"`
	ModerationStatus ModerationStatus `json:"moderation_status"`
	CreatedAt        string           `json:"created_at"`
	// DeviceContext is what you sent as Device, then what the User-Agent
	// revealed. Nil when neither is known.
	DeviceContext *DeviceContext `json:"device_context"`
}

// FeedbackListParams are the query parameters for GET /feedback.
type FeedbackListParams struct {
	PaginationParams
	Status *PostStatus `url:"status,omitempty"`
}

// FeedbackCreateParams are the parameters for POST /feedback.
type FeedbackCreateParams struct {
	Title  string        `json:"title"`
	Email  string        `json:"email"`
	Body   string        `json:"body,omitempty"`
	Name   string        `json:"name,omitempty"`
	Locale Locale        `json:"locale,omitempty"`
	Device *DeviceParams `json:"device,omitempty"`
}

// FeedbackResource wraps the /feedback endpoints.
type FeedbackResource struct {
	client *Client
}

// List fetches GET /feedback — auto-paging.
func (r *FeedbackResource) List(ctx context.Context, params FeedbackListParams, opts ...CallOption) (*Page[Feedback], error) {
	return listPage[Feedback](r.client, ctx, "/feedback", params, opts...)
}

// Get fetches GET /feedback/:id.
func (r *FeedbackResource) Get(ctx context.Context, id string, opts ...CallOption) (*Feedback, error) {
	var out Feedback
	if err := r.client.unwrap(ctx, http.MethodGet, "/feedback/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /feedback. Metered against the same monthly submission
// quota as submissions.Create.
func (r *FeedbackResource) Create(ctx context.Context, params FeedbackCreateParams, opts ...CallOption) (*Feedback, error) {
	var out Feedback
	if err := r.client.unwrap(ctx, http.MethodPost, "/feedback", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /feedback/:id — move it along the board, retitle it, or make
// it private.
func (r *FeedbackResource) Update(ctx context.Context, id string, params PostUpdateParams, opts ...CallOption) (*Feedback, error) {
	var out Feedback
	if err := r.client.unwrap(ctx, http.MethodPatch, "/feedback/"+encodePathSegment(id), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /feedback/:id — permanent, with its votes and comments.
// Needs a key with the admin scope.
func (r *FeedbackResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/feedback/"+encodePathSegment(id), nil, opts...)
}
