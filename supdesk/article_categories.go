package supdesk

import (
	"context"
	"net/http"
)

// ArticleCategory is a help center category.
type ArticleCategory struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	CreatedAt   string `json:"created_at"`
}

// ArticleCategoryListParams are the query parameters for GET /article-categories.
type ArticleCategoryListParams struct {
	PaginationParams
}

// ArticleCategoryCreateParams are the parameters for POST /article-categories.
type ArticleCategoryCreateParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	SortOrder   *int   `json:"sort_order,omitempty"`
}

// ArticleCategoryUpdateParams are the parameters for
// PATCH /article-categories/:id. Every field is optional.
type ArticleCategoryUpdateParams struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	SortOrder   *int   `json:"sort_order,omitempty"`
}

// ArticleCategoriesResource wraps the /article-categories endpoints.
type ArticleCategoriesResource struct {
	client *Client
}

// List fetches GET /article-categories — auto-paging.
func (r *ArticleCategoriesResource) List(ctx context.Context, params ArticleCategoryListParams, opts ...CallOption) (*Page[ArticleCategory], error) {
	return listPage[ArticleCategory](r.client, ctx, "/article-categories", params, opts...)
}

// Get fetches GET /article-categories/:id.
func (r *ArticleCategoriesResource) Get(ctx context.Context, id string, opts ...CallOption) (*ArticleCategory, error) {
	var out ArticleCategory
	if err := r.client.unwrap(ctx, http.MethodGet, "/article-categories/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /article-categories. Requires a paid plan.
func (r *ArticleCategoriesResource) Create(ctx context.Context, params ArticleCategoryCreateParams, opts ...CallOption) (*ArticleCategory, error) {
	var out ArticleCategory
	if err := r.client.unwrap(ctx, http.MethodPost, "/article-categories", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /article-categories/:id. Requires a paid plan.
func (r *ArticleCategoriesResource) Update(ctx context.Context, id string, params ArticleCategoryUpdateParams, opts ...CallOption) (*ArticleCategory, error) {
	var out ArticleCategory
	if err := r.client.unwrap(ctx, http.MethodPatch, "/article-categories/"+encodePathSegment(id), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /article-categories/:id. Requires a paid plan.
func (r *ArticleCategoriesResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/article-categories/"+encodePathSegment(id), nil, opts...)
}
