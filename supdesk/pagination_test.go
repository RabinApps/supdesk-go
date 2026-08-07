package supdesk

import (
	"context"
	"errors"
	"testing"
)

// fakePages builds a pageFetcher that replays the given pages and records the
// limit/offset of each fetch. Tests seed the initial page via the fetcher so
// the pages line up: the fetcher yields pages[i] on its (i+1)th call.
func fakePages(pages ...*PaginatedResponse[int]) (pageFetcher[int], *[][]int) {
	var calls [][]int
	i := 0
	fetch := func(ctx context.Context, limit, offset *int) (*PaginatedResponse[int], error) {
		l, o := 0, 0
		if limit != nil {
			l = *limit
		}
		if offset != nil {
			o = *offset
		}
		calls = append(calls, []int{l, o})
		if i >= len(pages) {
			return &PaginatedResponse[int]{Data: []int{}, Pagination: PaginationMeta{}}, nil
		}
		p := pages[i]
		i++
		return p, nil
	}
	return fetch, &calls
}

// seedPage fetches the first page through the fetcher and wraps it.
func seedPage(t *testing.T, fetch pageFetcher[int]) *Page[int] {
	t.Helper()
	resp, err := fetch(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("seed fetch: %v", err)
	}
	return newPage(resp, fetch)
}

func twoPages() []*PaginatedResponse[int] {
	return []*PaginatedResponse[int]{
		{Data: []int{1, 2}, Pagination: PaginationMeta{Limit: 2, Offset: 0, HasMore: true}},
		{Data: []int{3, 4}, Pagination: PaginationMeta{Limit: 2, Offset: 2, HasMore: false}},
	}
}

func TestPageHasNextPage(t *testing.T) {
	withData := newPage(&PaginatedResponse[int]{
		Data: []int{1}, Pagination: PaginationMeta{HasMore: true},
	}, nil)
	if !withData.HasNextPage() {
		t.Error("has_more with data should report a next page")
	}

	// The guard: a lying server says has_more but returns nothing — stop.
	empty := newPage(&PaginatedResponse[int]{
		Data: []int{}, Pagination: PaginationMeta{HasMore: true},
	}, nil)
	if empty.HasNextPage() {
		t.Error("has_more with empty data must not report a next page")
	}

	done := newPage(&PaginatedResponse[int]{
		Data: []int{1}, Pagination: PaginationMeta{HasMore: false},
	}, nil)
	if done.HasNextPage() {
		t.Error("has_more=false should not report a next page")
	}
}

func TestPageNextAdvancesByReturnedLength(t *testing.T) {
	fetch, calls := fakePages(twoPages()...)
	page := seedPage(t, fetch)

	next, err := page.Next(context.Background())
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if len(next.Data) != 2 || next.Data[0] != 3 {
		t.Errorf("Next data = %v", next.Data)
	}
	// calls[0] is the seed fetch (0,0); calls[1] is the paged fetch.
	if got := (*calls)[1]; got[0] != 2 || got[1] != 2 {
		t.Errorf("fetch args = %v, want limit=2 offset=2", got)
	}
}

func TestPageNextAdvancesByShortPageLength(t *testing.T) {
	// A short page (server returned 1 item despite limit 25) must advance by 1,
	// not by 25, so items are never skipped.
	fetch, calls := fakePages(
		&PaginatedResponse[int]{Data: []int{1}, Pagination: PaginationMeta{Limit: 25, Offset: 0, HasMore: true}},
		&PaginatedResponse[int]{Data: []int{2}, Pagination: PaginationMeta{Limit: 25, Offset: 1, HasMore: false}},
	)
	page := seedPage(t, fetch)
	_, err := page.Next(context.Background())
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if got := (*calls)[1]; got[1] != 1 {
		t.Errorf("offset = %d, want 1 (advance by returned length, not limit)", got[1])
	}
}

func TestPageNextLastPage(t *testing.T) {
	page := newPage(&PaginatedResponse[int]{Data: []int{1}, Pagination: PaginationMeta{HasMore: false}}, nil)
	if _, err := page.Next(context.Background()); !errors.Is(err, ErrNoNextPage) {
		t.Errorf("Next on last page = %v, want ErrNoNextPage", err)
	}
}

func TestPageNextPropagatesFetchError(t *testing.T) {
	sentinel := errors.New("fetch failed")
	fetch := func(ctx context.Context, limit, offset *int) (*PaginatedResponse[int], error) {
		return nil, sentinel
	}
	page := newPage(&PaginatedResponse[int]{Data: []int{1}, Pagination: PaginationMeta{HasMore: true}}, fetch)
	if _, err := page.Next(context.Background()); !errors.Is(err, sentinel) {
		t.Errorf("Next = %v, want %v", err, sentinel)
	}
}

func TestPageAllWalksEveryPage(t *testing.T) {
	fetch, _ := fakePages(twoPages()...)
	page := seedPage(t, fetch)

	var got []int
	for item, err := range page.All(context.Background()) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		got = append(got, item)
	}
	if len(got) != 4 || got[0] != 1 || got[3] != 4 {
		t.Errorf("All items = %v, want [1 2 3 4]", got)
	}
}

func TestPageAllStopsOnLyingServer(t *testing.T) {
	page := newPage(&PaginatedResponse[int]{Data: []int{}, Pagination: PaginationMeta{HasMore: true}}, nil)
	n := 0
	for range page.All(context.Background()) {
		n++
	}
	if n != 0 {
		t.Errorf("All yielded %d items, want 0", n)
	}
}

func TestPageAllEarlyBreak(t *testing.T) {
	fetch, _ := fakePages(twoPages()...)
	page := seedPage(t, fetch)

	n := 0
	for item, err := range page.All(context.Background()) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		n++
		if item == 2 {
			break
		}
	}
	if n != 2 {
		t.Errorf("All yielded %d items before break, want 2", n)
	}
}

func TestPageAllPropagatesError(t *testing.T) {
	sentinel := errors.New("page fetch failed")
	fetch := func(ctx context.Context, limit, offset *int) (*PaginatedResponse[int], error) {
		return nil, sentinel
	}
	page := newPage(&PaginatedResponse[int]{Data: []int{1}, Pagination: PaginationMeta{HasMore: true}}, fetch)

	var got []int
	var gotErr error
	for item, err := range page.All(context.Background()) {
		if err != nil {
			gotErr = err
			break
		}
		got = append(got, item)
	}
	if !errors.Is(gotErr, sentinel) {
		t.Errorf("All error = %v, want %v", gotErr, sentinel)
	}
	if len(got) != 1 {
		t.Errorf("items before error = %v, want [1]", got)
	}
}

func TestPageToSlice(t *testing.T) {
	fetch, _ := fakePages(twoPages()...)
	page := seedPage(t, fetch)
	items, err := page.ToSlice(context.Background())
	if err != nil {
		t.Fatalf("ToSlice: %v", err)
	}
	if len(items) != 4 {
		t.Errorf("ToSlice = %v", items)
	}
}

func TestPageAllNilLimitOnNext(t *testing.T) {
	// Server did not return a limit; the pager must not invent limit=0.
	fetch, calls := fakePages(
		&PaginatedResponse[int]{Data: []int{1}, Pagination: PaginationMeta{Limit: 0, Offset: 0, HasMore: true}},
		&PaginatedResponse[int]{Data: []int{2}, Pagination: PaginationMeta{Limit: 0, Offset: 1, HasMore: false}},
	)
	page := seedPage(t, fetch)
	_, err := page.Next(context.Background())
	if err != nil {
		t.Fatalf("Next: %v", err)
	}
	if got := (*calls)[1]; got[0] != 0 {
		t.Errorf("limit = %d, want 0 (unset)", got[0])
	}
}

func TestNewPageGuards(t *testing.T) {
	p := newPage[int](nil, nil)
	if p == nil || p.Data == nil {
		t.Errorf("newPage(nil) = %+v", p)
	}
	p2 := newPage(&PaginatedResponse[int]{Data: nil}, nil)
	if p2.Data == nil {
		t.Error("newPage with nil data should default to empty slice")
	}
}
