package supdesk

import (
	"context"
	"net/http"

	"github.com/rabinapps/supdesk-go/supdesk/internal/query"
)

// ArticleStatus is the publication status of a help center article.
type ArticleStatus string

const (
	ArticleStatusDraft     ArticleStatus = "draft"
	ArticleStatusPublished ArticleStatus = "published"
	ArticleStatusArchived  ArticleStatus = "archived"
)

// Article is a help center article.
type Article struct {
	ID              string        `json:"id"`
	Title           string        `json:"title"`
	Slug            string        `json:"slug"`
	Body            string        `json:"body"`
	Excerpt         string        `json:"excerpt"`
	Status          ArticleStatus `json:"status"`
	CategoryID      *string       `json:"category_id"`
	PublishedAt     *string       `json:"published_at"`
	HelpfulCount    int           `json:"helpful_count"`
	NotHelpfulCount int           `json:"not_helpful_count"`
	CreatedAt       string        `json:"created_at"`
	UpdatedAt       string        `json:"updated_at"`
}

// ArticleSearchResult is a search hit — a projection, not a full article.
type ArticleSearchResult struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Slug         string  `json:"slug"`
	CategorySlug *string `json:"category_slug"`
	CategoryName *string `json:"category_name"`
	Snippet      string  `json:"snippet"`
	Rank         float64 `json:"rank"`
}

// ArticleListParams are the query parameters for GET /articles.
type ArticleListParams struct {
	PaginationParams
	Status     *ArticleStatus `url:"status,omitempty"`
	CategoryID *string        `url:"category_id,omitempty"`
}

// ArticleSearchParams are the query parameters for GET /articles/search.
type ArticleSearchParams struct {
	Q     string `url:"q"`
	Limit *int   `url:"limit,omitempty"`
}

// ArticleCreateParams are the parameters for POST /articles.
type ArticleCreateParams struct {
	Title      string  `json:"title"`
	Body       string  `json:"body,omitempty"`
	Excerpt    string  `json:"excerpt,omitempty"`
	Slug       string  `json:"slug,omitempty"`
	CategoryID *string `json:"category_id,omitempty"`
}

// ArticleUpdateParams are the parameters for PATCH /articles/:id — also how an
// article is published. Every field is optional.
type ArticleUpdateParams struct {
	Title string `json:"title,omitempty"`
	// Body is cleared by a pointer to "".
	Body *string `json:"body,omitempty"`
	// Excerpt is cleared by a pointer to "".
	Excerpt *string `json:"excerpt,omitempty"`
	Slug    string  `json:"slug,omitempty"`
	// CategoryID is cleared by a pointer to "", which leaves the article
	// uncategorised.
	CategoryID *string        `json:"category_id,omitempty"`
	Status     *ArticleStatus `json:"status,omitempty"`
}

// ArticlesResource wraps the /articles endpoints.
type ArticlesResource struct {
	client *Client
}

// List fetches GET /articles — auto-paging.
func (r *ArticlesResource) List(ctx context.Context, params ArticleListParams, opts ...CallOption) (*Page[Article], error) {
	return listPage[Article](r.client, ctx, "/articles", params, opts...)
}

// Search fetches GET /articles/search. Returns ranked projections rather than
// full articles, and is not paginated — pass limit (max 100) to widen the
// result set.
func (r *ArticlesResource) Search(ctx context.Context, params ArticleSearchParams, opts ...CallOption) ([]ArticleSearchResult, error) {
	var out []ArticleSearchResult
	if err := r.client.unwrap(ctx, http.MethodGet, "/articles/search", query.ToQuery(params), nil, &out, opts...); err != nil {
		return nil, err
	}
	return out, nil
}

// Get fetches GET /articles/:id.
func (r *ArticlesResource) Get(ctx context.Context, id string, opts ...CallOption) (*Article, error) {
	var out Article
	if err := r.client.unwrap(ctx, http.MethodGet, "/articles/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /articles — creates a draft.
func (r *ArticlesResource) Create(ctx context.Context, params ArticleCreateParams, opts ...CallOption) (*Article, error) {
	var out Article
	if err := r.client.unwrap(ctx, http.MethodPost, "/articles", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /articles/:id — also how an article is published.
func (r *ArticlesResource) Update(ctx context.Context, id string, params ArticleUpdateParams, opts ...CallOption) (*Article, error) {
	var out Article
	if err := r.client.unwrap(ctx, http.MethodPatch, "/articles/"+encodePathSegment(id), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /articles/:id.
func (r *ArticlesResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/articles/"+encodePathSegment(id), nil, opts...)
}
