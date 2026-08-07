package supdesk

import (
	"context"
	"net/http"
)

// SubmissionType is the kind of a submission.
type SubmissionType string

const (
	SubmissionTypeBug     SubmissionType = "bug"
	SubmissionTypeFeature SubmissionType = "feature"
)

// PostStatus is the shared workflow status across submissions and feedback.
type PostStatus string

const (
	PostStatusOpen       PostStatus = "open"
	PostStatusPlanned    PostStatus = "planned"
	PostStatusInProgress PostStatus = "in_progress"
	PostStatusDone       PostStatus = "done"
)

// Locale is a locale SupDesk accepts for end-user notification emails and
// content.
type Locale string

const (
	LocaleEN Locale = "en"
	LocaleDE Locale = "de"
	LocaleES Locale = "es"
	LocaleFR Locale = "fr"
	LocaleIT Locale = "it"
	LocaleJA Locale = "ja"
	LocaleRU Locale = "ru"
	LocaleZH Locale = "zh"
)

// Submission is a bug report or feature request.
type Submission struct {
	ID        string         `json:"id"`
	Type      SubmissionType `json:"type"`
	Title     string         `json:"title"`
	Body      string         `json:"body"`
	Status    PostStatus     `json:"status"`
	CreatedAt string         `json:"created_at"`
}

// SubmissionsListParams are the query parameters for GET /submissions.
type SubmissionsListParams struct {
	PaginationParams
	Status *PostStatus     `url:"status,omitempty"`
	Type   *SubmissionType `url:"type,omitempty"`
}

// SubmissionsCreateParams are the parameters for POST /submissions.
type SubmissionsCreateParams struct {
	Type   SubmissionType `json:"type"`
	Title  string         `json:"title"`
	Email  string         `json:"email"`
	Body   string         `json:"body,omitempty"`
	Name   string         `json:"name,omitempty"`
	Locale Locale         `json:"locale,omitempty"`
}

// SubmissionsResource wraps the /submissions endpoints.
type SubmissionsResource struct {
	client *Client
}

// List fetches GET /submissions — auto-paging.
func (r *SubmissionsResource) List(ctx context.Context, params SubmissionsListParams, opts ...CallOption) (*Page[Submission], error) {
	return listPage[Submission](r.client, ctx, "/submissions", params, opts...)
}

// Get fetches GET /submissions/:id.
func (r *SubmissionsResource) Get(ctx context.Context, id string, opts ...CallOption) (*Submission, error) {
	var out Submission
	if err := r.client.unwrap(ctx, http.MethodGet, "/submissions/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /submissions. Counts against the monthly submission quota
// and requires a paid plan.
func (r *SubmissionsResource) Create(ctx context.Context, params SubmissionsCreateParams, opts ...CallOption) (*Submission, error) {
	var out Submission
	if err := r.client.unwrap(ctx, http.MethodPost, "/submissions", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
