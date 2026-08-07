package supdesk

import (
	"context"
	"iter"
)

// PaginationMeta is the `pagination` object every SupDesk list endpoint
// returns.
type PaginationMeta struct {
	Limit   int  `json:"limit"`
	Offset  int  `json:"offset"`
	HasMore bool `json:"has_more"`
}

// PaginatedResponse is the envelope every SupDesk list endpoint returns.
type PaginatedResponse[T any] struct {
	Data       []T            `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// PaginationParams carries the shared limit/offset parameters accepted by
// every list endpoint. Pointers distinguish "unset" from an explicit zero.
type PaginationParams struct {
	Limit  *int `url:"limit,omitempty"`
	Offset *int `url:"offset,omitempty"`
}

// pageFetcher fetches a single page of results. nil limit/offset means "leave
// the caller's value untouched".
type pageFetcher[T any] func(ctx context.Context, limit, offset *int) (*PaginatedResponse[T], error)

// Page is one page of results, which also knows how to fetch the next one.
type Page[T any] struct {
	Data       []T
	Pagination PaginationMeta

	fetch pageFetcher[T]
}

// newPage wraps a list response into a Page. Guarded so a lying server can
// never cause an infinite loop downstream.
func newPage[T any](resp *PaginatedResponse[T], fetch pageFetcher[T]) *Page[T] {
	if resp == nil {
		resp = &PaginatedResponse[T]{}
	}
	if resp.Data == nil {
		resp.Data = []T{}
	}
	return &Page[T]{
		Data:       resp.Data,
		Pagination: resp.Pagination,
		fetch:      fetch,
	}
}

// HasNextPage reports whether another page exists.
//
// An empty page is treated as the end even when the server says has_more.
// Trusting the flag alone would spin forever against a buggy or racing
// response, which is a much worse failure than stopping one page early.
func (p *Page[T]) HasNextPage() bool {
	return p.Pagination.HasMore && len(p.Data) > 0
}

// Next fetches the next page, advancing by what was actually returned rather
// than by limit so a short page never causes items to be skipped. Returns
// ErrNoNextPage if this is the last page.
func (p *Page[T]) Next(ctx context.Context) (*Page[T], error) {
	if !p.HasNextPage() {
		return nil, ErrNoNextPage
	}

	offset := p.Pagination.Offset + len(p.Data)
	var limit *int
	if p.Pagination.Limit > 0 {
		l := p.Pagination.Limit
		limit = &l
	}

	resp, err := p.fetch(ctx, limit, &offset)
	if err != nil {
		return nil, err
	}
	return newPage(resp, p.fetch), nil
}

// All walks every item across every remaining page as a range-over-func
// iterator, the Go analog of the Node SDK's async iterator:
//
//	for sub, err := range page.All(ctx) {
//	    if err != nil { return err }
//	    …
//	}
//
// A non-nil error is yielded once (with the zero value) and iteration stops.
func (p *Page[T]) All(ctx context.Context) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		page := p
		for {
			for _, item := range page.Data {
				if !yield(item, nil) {
					return
				}
			}
			if !page.HasNextPage() {
				return
			}
			next, err := page.Next(ctx)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			page = next
		}
	}
}

// ToSlice collects every item across every page into a slice. Prefer iterating
// with All for large result sets — this buys the whole collection into memory
// and issues one request per page.
func (p *Page[T]) ToSlice(ctx context.Context) ([]T, error) {
	var items []T
	for item, err := range p.All(ctx) {
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}
