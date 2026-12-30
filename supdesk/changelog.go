package supdesk

import (
	"context"
	"net/http"

	"github.com/rabinapps/supdesk-go/supdesk/internal/query"
)

// ChangelogStatus is the publication status of a changelog entry.
type ChangelogStatus string

const (
	ChangelogStatusDraft     ChangelogStatus = "draft"
	ChangelogStatusScheduled ChangelogStatus = "scheduled"
	ChangelogStatusPublished ChangelogStatus = "published"
)

// ChangelogEntry is a public changelog entry.
type ChangelogEntry struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
	// Labels holds "new", "improved" or "fixed".
	Labels      []string        `json:"labels"`
	PublishedAt *string         `json:"published_at"`
	Locale      Locale          `json:"locale"`
	Version     string          `json:"version"`
	Status      ChangelogStatus `json:"status,omitempty"`
}

// ChangelogListParams are the query parameters for GET /changelog.
type ChangelogListParams struct {
	PaginationParams
	Locale *Locale `url:"locale,omitempty"`
}

// ChangelogGetParams are the query parameters for GET /changelog/:id.
type ChangelogGetParams struct {
	Locale *Locale `url:"locale,omitempty"`
}

// ChangelogCreateParams are the parameters for POST /changelog.
type ChangelogCreateParams struct {
	Title string `json:"title"`
	Body  string `json:"body,omitempty"`
	// Labels accepts "new", "improved" and "fixed", in lowercase. The API drops
	// anything else.
	Labels  []string        `json:"labels,omitempty"`
	Version string          `json:"version,omitempty"`
	Status  ChangelogStatus `json:"status,omitempty"`
	Locale  Locale          `json:"locale,omitempty"`
}

// ChangelogUpdateParams are the parameters for PATCH /changelog/:id. Every
// field is optional.
type ChangelogUpdateParams struct {
	Title string `json:"title,omitempty"`
	// Body is cleared by a pointer to "".
	Body *string `json:"body,omitempty"`
	// Labels accepts "new", "improved" and "fixed", in lowercase. The API drops
	// anything else. A pointer to an empty slice removes them all.
	Labels  *[]string       `json:"labels,omitempty"`
	Version string          `json:"version,omitempty"`
	Status  ChangelogStatus `json:"status,omitempty"`
	Locale  Locale          `json:"locale,omitempty"`
}

// ChangelogResource wraps the /changelog endpoints.
type ChangelogResource struct {
	client *Client
}

// List fetches GET /changelog — auto-paging.
func (r *ChangelogResource) List(ctx context.Context, params ChangelogListParams, opts ...CallOption) (*Page[ChangelogEntry], error) {
	return listPage[ChangelogEntry](r.client, ctx, "/changelog", params, opts...)
}

// Get fetches GET /changelog/:id.
func (r *ChangelogResource) Get(ctx context.Context, id string, params ChangelogGetParams, opts ...CallOption) (*ChangelogEntry, error) {
	var out ChangelogEntry
	if err := r.client.unwrap(ctx, http.MethodGet, "/changelog/"+encodePathSegment(id), query.ToQuery(params), nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /changelog.
func (r *ChangelogResource) Create(ctx context.Context, params ChangelogCreateParams, opts ...CallOption) (*ChangelogEntry, error) {
	var out ChangelogEntry
	if err := r.client.unwrap(ctx, http.MethodPost, "/changelog", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /changelog/:id.
func (r *ChangelogResource) Update(ctx context.Context, id string, params ChangelogUpdateParams, opts ...CallOption) (*ChangelogEntry, error) {
	var out ChangelogEntry
	if err := r.client.unwrap(ctx, http.MethodPatch, "/changelog/"+encodePathSegment(id), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /changelog/:id.
func (r *ChangelogResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/changelog/"+encodePathSegment(id), nil, opts...)
}
