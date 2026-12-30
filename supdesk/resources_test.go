package supdesk

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"
)

const (
	submissionJSON    = `{"id":"s1","type":"bug","title":"T","body":"B","status":"open","is_private":false,"moderation_status":"published","created_at":"2026-01-01T00:00:00Z"}`
	feedbackJSON      = `{"id":"f1","type":"feedback","title":"T","body":"B","status":"open","is_private":false,"moderation_status":"published","created_at":"2026-01-01T00:00:00Z"}`
	changelogJSON     = `{"id":"c1","title":"T","body":"B","labels":["New"],"published_at":null,"locale":"en","version":"1.0.0","status":"published"}`
	threadJSON        = `{"id":"t1","end_user_id":"e1","subject":"S","status":"open","created_at":"2026-01-01T00:00:00Z","messages":[{"id":"m1","sender":"end_user","member_id":null,"body":"hi","via":"email","created_at":"2026-01-01T00:00:00Z"}]}`
	messageJSON       = `{"id":"m1","sender":"end_user","member_id":null,"body":"hi","via":"email","created_at":"2026-01-01T00:00:00Z"}`
	waitlistJSON      = `{"id":"w1","email":"a@b.c","status":"waiting","position":3,"referral_count":0,"referral_code":"r","token":"t","source":"web","created_at":"2026-01-01T00:00:00Z","invited_at":null,"joined_at":null}`
	betaProgramJSON   = `{"id":"b1","project_id":"p1","name":"N","version":"1.0","slug":"n","summary":"s","access_url":"u","access_instructions":"i","status":"active","allow_public_signup":false,"feedback_deadline":null,"created_at":"2026-01-01T00:00:00Z"}`
	betaTesterJSON    = `{"id":"t1","beta_program_id":"b1","email":"a@b.c","token":"tok","source":"web","status":"invited","end_user_id":null,"invited_at":null,"joined_at":null}`
	articleJSON       = `{"id":"a1","title":"T","slug":"t","body":"B","excerpt":"E","status":"draft","category_id":null,"published_at":null,"helpful_count":0,"not_helpful_count":0,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`
	articleSearchJSON = `{"id":"a1","title":"T","slug":"t","category_slug":null,"category_name":null,"snippet":"...matched...","rank":1}`
	categoryJSON      = `{"id":"ac1","name":"N","slug":"n","description":"d","sort_order":0,"created_at":"2026-01-01T00:00:00Z"}`
)

func data(body string) string { return `{"data":` + body + `}` }

func TestSubmissionsResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/submissions", status: 200,
			body: `{"data":[` + submissionJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/submissions/s1", status: 200, body: data(submissionJSON)},
		fixtureRoute{method: http.MethodPost, path: "/submissions", status: 200, body: data(submissionJSON)},
	)

	status := PostStatusOpen
	page, err := f.client.Submissions.List(context.Background(), SubmissionsListParams{Status: &status})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Data) != 1 || page.Data[0].Type != SubmissionTypeBug {
		t.Errorf("page = %+v", page.Data)
	}
	f.assertLast(t, http.MethodGet, "/submissions", url.Values{"status": {"open"}}, "")

	if _, err := f.client.Submissions.Get(context.Background(), "s1"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/submissions/s1", nil, "")

	sub, err := f.client.Submissions.Create(context.Background(), SubmissionsCreateParams{
		Type: SubmissionTypeFeature, Title: "T", Email: "u@e.com",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if sub.ID != "s1" {
		t.Errorf("sub = %+v", sub)
	}
	f.assertLast(t, http.MethodPost, "/submissions", nil,
		`{"type":"feature","title":"T","email":"u@e.com"}`)

	backlog := PostStatusBacklog
	if _, err := f.client.Submissions.List(context.Background(), SubmissionsListParams{Status: &backlog}); err != nil {
		t.Fatalf("List(backlog): %v", err)
	}
	f.assertLast(t, http.MethodGet, "/submissions", url.Values{"status": {"backlog"}}, "")

	if _, err := f.client.Submissions.Create(context.Background(), SubmissionsCreateParams{
		Type: SubmissionTypeBug, Title: "T", Email: "u@e.com", Locale: LocaleAR,
	}); err != nil {
		t.Fatalf("Create(ar): %v", err)
	}
	f.assertLast(t, http.MethodPost, "/submissions", nil,
		`{"type":"bug","title":"T","email":"u@e.com","locale":"ar"}`)
}

func TestFeedbackResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/feedback", status: 200,
			body: `{"data":[` + feedbackJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/feedback/f1", status: 200, body: data(feedbackJSON)},
		fixtureRoute{method: http.MethodPost, path: "/feedback", status: 200, body: data(feedbackJSON)},
	)

	if _, err := f.client.Feedback.List(context.Background(), FeedbackListParams{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/feedback", nil, "")

	fb, err := f.client.Feedback.Get(context.Background(), "f1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if fb.ID != "f1" {
		t.Errorf("fb = %+v", fb)
	}
	f.assertLast(t, http.MethodGet, "/feedback/f1", nil, "")

	if _, err := f.client.Feedback.Create(context.Background(), FeedbackCreateParams{
		Title: "T", Email: "u@e.com",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/feedback", nil, `{"title":"T","email":"u@e.com"}`)
}

func TestChangelogResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/changelog", status: 200,
			body: `{"data":[` + changelogJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/changelog/c1", status: 200, body: data(changelogJSON)},
		fixtureRoute{method: http.MethodPost, path: "/changelog", status: 200, body: data(changelogJSON)},
		fixtureRoute{method: http.MethodPatch, path: "/changelog/c1", status: 200, body: data(changelogJSON)},
		fixtureRoute{method: http.MethodDelete, path: "/changelog/c1", status: 204},
	)

	locale := LocaleEN
	page, err := f.client.Changelog.List(context.Background(), ChangelogListParams{Locale: &locale})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Data) != 1 || len(page.Data[0].Labels) != 1 {
		t.Errorf("page = %+v", page.Data)
	}
	f.assertLast(t, http.MethodGet, "/changelog", url.Values{"locale": {"en"}}, "")

	entry, err := f.client.Changelog.Get(context.Background(), "c1", ChangelogGetParams{Locale: &locale})
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if entry.ID != "c1" {
		t.Errorf("entry = %+v", entry)
	}
	f.assertLast(t, http.MethodGet, "/changelog/c1", url.Values{"locale": {"en"}}, "")

	if _, err := f.client.Changelog.Create(context.Background(), ChangelogCreateParams{Title: "T"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/changelog", nil, `{"title":"T"}`)

	if _, err := f.client.Changelog.Update(context.Background(), "c1", ChangelogUpdateParams{
		Status: ChangelogStatusPublished,
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	f.assertLast(t, http.MethodPatch, "/changelog/c1", nil, `{"status":"published"}`)

	if err := f.client.Changelog.Delete(context.Background(), "c1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/changelog/c1", nil, "")
}

func TestMessagesResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/messages", status: 200,
			body: `{"data":[` + threadJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/messages/t1", status: 200, body: data(threadJSON)},
		fixtureRoute{method: http.MethodPost, path: "/messages", status: 200, body: data(threadJSON)},
		fixtureRoute{method: http.MethodPatch, path: "/messages/t1", status: 200, body: data(threadJSON)},
		fixtureRoute{method: http.MethodDelete, path: "/messages/t1", status: 204},
		fixtureRoute{method: http.MethodPost, path: "/messages/t1/messages", status: 200, body: data(messageJSON)},
	)

	if _, err := f.client.Messages.List(context.Background(), ThreadListParams{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/messages", nil, "")

	thread, err := f.client.Messages.Get(context.Background(), "t1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(thread.Messages) != 1 {
		t.Errorf("thread = %+v", thread)
	}
	f.assertLast(t, http.MethodGet, "/messages/t1", nil, "")

	if _, err := f.client.Messages.Create(context.Background(), ThreadCreateParams{
		Email: "u@e.com",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/messages", nil, `{"email":"u@e.com"}`)

	status := ThreadStatusClosed
	if _, err := f.client.Messages.Update(context.Background(), "t1", ThreadUpdateParams{
		Status: &status,
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	f.assertLast(t, http.MethodPatch, "/messages/t1", nil, `{"status":"closed"}`)

	if err := f.client.Messages.Delete(context.Background(), "t1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/messages/t1", nil, "")

	msg, err := f.client.Messages.AddMessage(context.Background(), "t1", MessageCreateParams{
		Body: "hi",
	})
	if err != nil {
		t.Fatalf("AddMessage: %v", err)
	}
	if msg.ID != "m1" {
		t.Errorf("msg = %+v", msg)
	}
	f.assertLast(t, http.MethodPost, "/messages/t1/messages", nil, `{"body":"hi"}`)
}

func TestWaitlistResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/waitlist/signups", status: 200,
			body: `{"data":[` + waitlistJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/waitlist/signups/w1", status: 200, body: data(waitlistJSON)},
		fixtureRoute{method: http.MethodPost, path: "/waitlist/signups", status: 200, body: data(waitlistJSON)},
		fixtureRoute{method: http.MethodPatch, path: "/waitlist/signups/w1", status: 200, body: data(waitlistJSON)},
		fixtureRoute{method: http.MethodDelete, path: "/waitlist/signups/w1", status: 204},
	)

	search := "a@"
	page, err := f.client.Waitlist.List(context.Background(), WaitlistListParams{Search: &search})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Data) != 1 {
		t.Errorf("page = %+v", page.Data)
	}
	f.assertLast(t, http.MethodGet, "/waitlist/signups", url.Values{"search": {"a@"}}, "")

	if _, err := f.client.Waitlist.Get(context.Background(), "w1"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/waitlist/signups/w1", nil, "")

	if _, err := f.client.Waitlist.Create(context.Background(), WaitlistCreateParams{
		Email: "a@b.c", ReferralCode: "ref",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/waitlist/signups", nil, `{"email":"a@b.c","referral_code":"ref"}`)

	if _, err := f.client.Waitlist.Update(context.Background(), "w1", WaitlistUpdateParams{
		Status: WaitlistStatusJoined,
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	f.assertLast(t, http.MethodPatch, "/waitlist/signups/w1", nil, `{"status":"joined"}`)

	if err := f.client.Waitlist.Delete(context.Background(), "w1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/waitlist/signups/w1", nil, "")
}

func TestBetaResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/beta/programs", status: 200,
			body: `{"data":[` + betaProgramJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/beta/programs/b1", status: 200, body: data(betaProgramJSON)},
		fixtureRoute{method: http.MethodPost, path: "/beta/programs", status: 200, body: data(betaProgramJSON)},
		fixtureRoute{method: http.MethodPatch, path: "/beta/programs/b1", status: 200, body: data(betaProgramJSON)},
		fixtureRoute{method: http.MethodDelete, path: "/beta/programs/b1", status: 204},
		fixtureRoute{method: http.MethodGet, path: "/beta/programs/b1/testers", status: 200,
			body: `{"data":[` + betaTesterJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/beta/programs/b1/testers/t1", status: 200, body: data(betaTesterJSON)},
		fixtureRoute{method: http.MethodPost, path: "/beta/programs/b1/testers", status: 200, body: data(betaTesterJSON)},
		fixtureRoute{method: http.MethodDelete, path: "/beta/programs/b1/testers/t1", status: 204},
	)

	if _, err := f.client.Beta.Programs.List(context.Background(), BetaProgramListParams{}); err != nil {
		t.Fatalf("Programs.List: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/beta/programs", nil, "")

	prog, err := f.client.Beta.Programs.Get(context.Background(), "b1")
	if err != nil {
		t.Fatalf("Programs.Get: %v", err)
	}
	if prog.Name != "N" {
		t.Errorf("prog = %+v", prog)
	}
	f.assertLast(t, http.MethodGet, "/beta/programs/b1", nil, "")

	if _, err := f.client.Beta.Programs.Create(context.Background(), BetaProgramCreateParams{
		Name: "N",
	}); err != nil {
		t.Fatalf("Programs.Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/beta/programs", nil, `{"name":"N"}`)

	if _, err := f.client.Beta.Programs.Update(context.Background(), "b1", BetaProgramUpdateParams{
		Name: "N2",
	}); err != nil {
		t.Fatalf("Programs.Update: %v", err)
	}
	f.assertLast(t, http.MethodPatch, "/beta/programs/b1", nil, `{"name":"N2"}`)

	if err := f.client.Beta.Programs.Delete(context.Background(), "b1"); err != nil {
		t.Fatalf("Programs.Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/beta/programs/b1", nil, "")

	if _, err := f.client.Beta.Testers.List(context.Background(), "b1", BetaTesterListParams{}); err != nil {
		t.Fatalf("Testers.List: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/beta/programs/b1/testers", nil, "")

	if _, err := f.client.Beta.Testers.Get(context.Background(), "b1", "t1"); err != nil {
		t.Fatalf("Testers.Get: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/beta/programs/b1/testers/t1", nil, "")

	if _, err := f.client.Beta.Testers.Create(context.Background(), "b1", BetaTesterCreateParams{
		Email: "a@b.c",
	}); err != nil {
		t.Fatalf("Testers.Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/beta/programs/b1/testers", nil, `{"email":"a@b.c"}`)

	if err := f.client.Beta.Testers.Delete(context.Background(), "b1", "t1"); err != nil {
		t.Fatalf("Testers.Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/beta/programs/b1/testers/t1", nil, "")
}

func TestArticlesResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/articles", status: 200,
			body: `{"data":[` + articleJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/articles/search", status: 200, body: data("[" + articleSearchJSON + "]")},
		fixtureRoute{method: http.MethodGet, path: "/articles/a1", status: 200, body: data(articleJSON)},
		fixtureRoute{method: http.MethodPost, path: "/articles", status: 200, body: data(articleJSON)},
		fixtureRoute{method: http.MethodPatch, path: "/articles/a1", status: 200, body: data(articleJSON)},
		fixtureRoute{method: http.MethodDelete, path: "/articles/a1", status: 204},
	)

	status := ArticleStatusPublished
	page, err := f.client.Articles.List(context.Background(), ArticleListParams{Status: &status})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(page.Data) != 1 || page.Data[0].Status != ArticleStatusDraft {
		t.Errorf("page = %+v", page.Data)
	}
	f.assertLast(t, http.MethodGet, "/articles", url.Values{"status": {"published"}}, "")

	limit := 10
	results, err := f.client.Articles.Search(context.Background(), ArticleSearchParams{Q: "login", Limit: &limit})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 || results[0].Rank != 1 {
		t.Errorf("results = %+v", results)
	}
	f.assertLast(t, http.MethodGet, "/articles/search", url.Values{"q": {"login"}, "limit": {"10"}}, "")

	art, err := f.client.Articles.Get(context.Background(), "a1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if art.ID != "a1" {
		t.Errorf("art = %+v", art)
	}
	f.assertLast(t, http.MethodGet, "/articles/a1", nil, "")

	if _, err := f.client.Articles.Create(context.Background(), ArticleCreateParams{
		Title: "T",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/articles", nil, `{"title":"T"}`)

	pubStatus := ArticleStatusPublished
	if _, err := f.client.Articles.Update(context.Background(), "a1", ArticleUpdateParams{
		Status: &pubStatus,
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	f.assertLast(t, http.MethodPatch, "/articles/a1", nil, `{"status":"published"}`)

	if err := f.client.Articles.Delete(context.Background(), "a1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/articles/a1", nil, "")
}

func TestArticleCategoriesResource(t *testing.T) {
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/article-categories", status: 200,
			body: `{"data":[` + categoryJSON + `],"pagination":{"limit":25,"offset":0,"has_more":false}}`},
		fixtureRoute{method: http.MethodGet, path: "/article-categories/ac1", status: 200, body: data(categoryJSON)},
		fixtureRoute{method: http.MethodPost, path: "/article-categories", status: 200, body: data(categoryJSON)},
		fixtureRoute{method: http.MethodPatch, path: "/article-categories/ac1", status: 200, body: data(categoryJSON)},
		fixtureRoute{method: http.MethodDelete, path: "/article-categories/ac1", status: 204},
	)

	if _, err := f.client.ArticleCategories.List(context.Background(), ArticleCategoryListParams{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/article-categories", nil, "")

	cat, err := f.client.ArticleCategories.Get(context.Background(), "ac1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if cat.Name != "N" {
		t.Errorf("cat = %+v", cat)
	}
	f.assertLast(t, http.MethodGet, "/article-categories/ac1", nil, "")

	if _, err := f.client.ArticleCategories.Create(context.Background(), ArticleCategoryCreateParams{
		Name: "N",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/article-categories", nil, `{"name":"N"}`)

	order := 5
	if _, err := f.client.ArticleCategories.Update(context.Background(), "ac1", ArticleCategoryUpdateParams{
		SortOrder: &order,
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	f.assertLast(t, http.MethodPatch, "/article-categories/ac1", nil, `{"sort_order":5}`)

	if err := f.client.ArticleCategories.Delete(context.Background(), "ac1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	f.assertLast(t, http.MethodDelete, "/article-categories/ac1", nil, "")
}

func TestResourceUnrecognisedErrorCode(t *testing.T) {
	// A 403 from somewhere other than the documented API (a proxy, a WAF)
	// still round-trips as a typed APIError, even with a code this SDK
	// doesn't recognise as one of its named constants.
	f := newFixture(t, fixtureRoute{
		method: http.MethodPost, path: "/submissions", status: 403,
		body: `{"error":{"code":"proxy_error","message":"Blocked upstream."}}`,
	})
	f.client.maxRetries = 0

	_, err := f.client.Submissions.Create(context.Background(), SubmissionsCreateParams{
		Type: SubmissionTypeBug, Title: "T", Email: "u@e.com",
	})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %T, want *APIError", err)
	}
	if apiErr.Status != 403 || apiErr.Code != ErrorCode("proxy_error") {
		t.Errorf("apiErr = %+v", apiErr)
	}
}

func TestResourcePathEscapesIDs(t *testing.T) {
	f := newFixture(t, fixtureRoute{
		method: http.MethodGet, path: "/submissions/a%2Fb", status: 200, body: data(submissionJSON),
	})
	if _, err := f.client.Submissions.Get(context.Background(), "a/b"); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := f.lastRequest().Path; got != "/submissions/a%2Fb" {
		t.Errorf("path = %q, want escaped id", got)
	}
}

func ptr[T any](v T) *T { return &v }

func TestUpdatesClearFields(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name, path, want string
		call             func(c *Client) error
	}{
		{"changelog", "/changelog/x", `{"body":"","labels":[]}`, func(c *Client) error {
			_, err := c.Changelog.Update(ctx, "x", ChangelogUpdateParams{Body: ptr(""), Labels: &[]string{}})
			return err
		}},
		{"article", "/articles/x", `{"body":"","excerpt":"","category_id":""}`, func(c *Client) error {
			_, err := c.Articles.Update(ctx, "x", ArticleUpdateParams{Body: ptr(""), Excerpt: ptr(""), CategoryID: ptr("")})
			return err
		}},
		{"article category", "/article-categories/x", `{"description":""}`, func(c *Client) error {
			_, err := c.ArticleCategories.Update(ctx, "x", ArticleCategoryUpdateParams{Description: ptr("")})
			return err
		}},
		{"beta program", "/beta/programs/x", `{"version":"","summary":"","access_url":"","access_instructions":"","feedback_deadline":""}`, func(c *Client) error {
			_, err := c.Beta.Programs.Update(ctx, "x", BetaProgramUpdateParams{
				Version: ptr(""), Summary: ptr(""), AccessURL: ptr(""), AccessInstructions: ptr(""), FeedbackDeadline: ptr(""),
			})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, fixtureRoute{method: http.MethodPatch, path: tt.path, status: 200, body: `{"data":{"id":"x"}}`})
			if err := tt.call(f.client); err != nil {
				t.Fatal(err)
			}
			f.assertLast(t, http.MethodPatch, tt.path, nil, tt.want)
		})
	}
}

// TestEndpointContracts pins method, path, query and body for the endpoints
// that do nothing beyond sending a request.
func TestEndpointContracts(t *testing.T) {
	ctx := context.Background()
	type row struct {
		name, method, path string
		query              url.Values
		body               string
		call               func(c *Client) error
	}
	rows := []row{
		{"submissions update", "PATCH", "/submissions/s1", nil, `{"status":"done","body":"","is_private":false}`, func(c *Client) error {
			_, err := c.Submissions.Update(ctx, "s1", PostUpdateParams{Status: ptr(PostStatusDone), Body: ptr(""), IsPrivate: ptr(false)})
			return err
		}},
		{"submissions delete", "DELETE", "/submissions/s1", nil, "", func(c *Client) error {
			return c.Submissions.Delete(ctx, "s1")
		}},
		{"submissions create with device", "POST", "/submissions", nil, `{"type":"bug","title":"T","email":"a@b.c","device":{"os":"iOS"}}`, func(c *Client) error {
			_, err := c.Submissions.Create(ctx, SubmissionsCreateParams{Type: SubmissionTypeBug, Title: "T", Email: "a@b.c", Device: &DeviceParams{OS: "iOS"}})
			return err
		}},
		{"feedback update", "PATCH", "/feedback/f1", nil, `{"title":"New"}`, func(c *Client) error {
			_, err := c.Feedback.Update(ctx, "f1", PostUpdateParams{Title: ptr("New")})
			return err
		}},
		{"feedback delete", "DELETE", "/feedback/f1", nil, "", func(c *Client) error {
			return c.Feedback.Delete(ctx, "f1")
		}},
		{"messages list filters", "GET", "/messages", url.Values{
			"priority": {"high"}, "claimed": {"false"}, "external_id": {"crm-42"},
			"updated_after": {"2026-07-01T00:00:00Z"}, "sort": {"updated_at"}, "order": {"asc"},
		}, "", func(c *Client) error {
			_, err := c.Messages.List(ctx, ThreadListParams{
				Priority: ptr(ThreadPriorityHigh), Claimed: ptr(false), ExternalID: ptr("crm-42"),
				UpdatedAfter: ptr("2026-07-01T00:00:00Z"), Sort: ptr("updated_at"), Order: ptr("asc"),
			})
			return err
		}},
		{"messages create for a customer", "POST", "/messages", nil, `{"email":"a@b.c","body":"Help","sender":"end_user","priority":"urgent","external_id":"crm-42","notify":false}`, func(c *Client) error {
			_, err := c.Messages.Create(ctx, ThreadCreateParams{
				Email: "a@b.c", Body: "Help", Sender: MessageSenderEndUser,
				Priority: ThreadPriorityUrgent, ExternalID: "crm-42", Notify: ptr(false),
			})
			return err
		}},
		{"messages update", "PATCH", "/messages/t1", nil, `{"status":"wont_fix","priority":"low"}`, func(c *Client) error {
			_, err := c.Messages.Update(ctx, "t1", ThreadUpdateParams{Status: ptr(ThreadStatusWontFix), Priority: ptr(ThreadPriorityLow)})
			return err
		}},
		{"messages add without notifying", "POST", "/messages/t1/messages", nil, `{"body":"On it","notify":false}`, func(c *Client) error {
			_, err := c.Messages.AddMessage(ctx, "t1", MessageCreateParams{Body: "On it", Notify: ptr(false)})
			return err
		}},
		{"messages claim", "POST", "/messages/t1/claim", nil, `{}`, func(c *Client) error {
			_, err := c.Messages.Claim(ctx, "t1", ThreadClaimParams{})
			return err
		}},
		{"messages release by force", "POST", "/messages/t1/release", nil, `{"force":true}`, func(c *Client) error {
			_, err := c.Messages.Release(ctx, "t1", ThreadClaimParams{Force: true})
			return err
		}},
		{"messages add note", "POST", "/messages/t1/notes", nil, `{"body":"Checked logs"}`, func(c *Client) error {
			_, err := c.Messages.AddNote(ctx, "t1", ThreadNoteCreateParams{Body: "Checked logs"})
			return err
		}},
		{"customers list", "GET", "/customers", url.Values{"q": {"jamie"}}, "", func(c *Client) error {
			_, err := c.Customers.List(ctx, CustomerListParams{Q: ptr("jamie")})
			return err
		}},
		{"customers create", "POST", "/customers", nil, `{"email":"a@b.c","name":"Jamie"}`, func(c *Client) error {
			_, err := c.Customers.Create(ctx, CustomerCreateParams{Email: "a@b.c", Name: "Jamie"})
			return err
		}},
		{"customers link", "PATCH", "/customers/c1", nil, `{"primary_customer_id":"c2"}`, func(c *Client) error {
			_, err := c.Customers.Update(ctx, "c1", CustomerUpdateParams{PrimaryCustomerID: ptr("c2")})
			return err
		}},
		{"customers unlink", "PATCH", "/customers/c1", nil, `{"primary_customer_id":null}`, func(c *Client) error {
			_, err := c.Customers.Unlink(ctx, "c1")
			return err
		}},
		{"customers delete", "DELETE", "/customers/c1", nil, "", func(c *Client) error {
			return c.Customers.Delete(ctx, "c1")
		}},
	}
	for _, tt := range rows {
		t.Run(tt.name, func(t *testing.T) {
			resp := `{"data":{"id":"x"}}`
			if tt.method == http.MethodGet {
				resp = `{"data":[{"id":"x"}],"pagination":{"limit":25,"offset":0,"has_more":false}}`
			}
			f := newFixture(t, fixtureRoute{method: tt.method, path: tt.path, status: 200, body: resp})
			if err := tt.call(f.client); err != nil {
				t.Fatalf("call: %v", err)
			}
			f.assertLast(t, tt.method, tt.path, tt.query, tt.body)

			failing := newFixture(t, fixtureRoute{method: tt.method, path: tt.path, status: 403,
				body: `{"error":{"code":"forbidden","message":"needs admin"}}`})
			if err := tt.call(failing.client); !IsCode(err, CodeForbidden) {
				t.Errorf("err = %v, want CodeForbidden", err)
			}
		})
	}
}

func TestThreadNotesAndHandoff(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t,
		fixtureRoute{method: http.MethodGet, path: "/messages/t1/notes", status: 200,
			body: `{"data":[{"id":"n1","thread_id":"t1","body":"hi","agent_name":"Triage","created_at":"2026-01-01T00:00:00Z"}],"next_cursor":"older"}`},
		fixtureRoute{method: http.MethodPost, path: "/messages/t1/handoff", status: 200,
			body: data(`{"thread":` + threadJSON + `,"note":{"id":"n2","body":"Charged twice"}}`)},
	)

	notes, err := f.client.Messages.ListNotes(ctx, "t1", ThreadNoteListParams{Limit: ptr(200), Cursor: ptr("abc")})
	if err != nil {
		t.Fatalf("ListNotes: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/messages/t1/notes", url.Values{"limit": {"200"}, "cursor": {"abc"}}, "")
	if len(notes.Data) != 1 || *notes.Data[0].AgentName != "Triage" || *notes.NextCursor != "older" {
		t.Errorf("notes = %+v", notes)
	}

	handoff, err := f.client.Messages.Handoff(ctx, "t1", ThreadHandoffParams{Note: "Charged twice", To: "billing"})
	if err != nil {
		t.Fatalf("Handoff: %v", err)
	}
	f.assertLast(t, http.MethodPost, "/messages/t1/handoff", nil, `{"note":"Charged twice","to":"billing"}`)
	if handoff.Thread.ID != "t1" || handoff.Note.ID != "n2" {
		t.Errorf("handoff = %+v", handoff)
	}

	if _, err := f.client.Messages.ListNotes(ctx, "missing", ThreadNoteListParams{}); err == nil {
		t.Error("ListNotes(missing) succeeded")
	}
}

func TestCustomerWithLinks(t *testing.T) {
	f := newFixture(t, fixtureRoute{method: http.MethodGet, path: "/customers/c1", status: 200,
		body: data(`{"id":"c1","email":"a@b.c","name":null,"primary_customer_id":null,"linked_customers":[{"id":"c2","email":"d@e.f","name":"D"}]}`)})

	got, err := f.client.Customers.Get(context.Background(), "c1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != "c1" || got.Name != nil || len(got.LinkedCustomers) != 1 || got.LinkedCustomers[0].ID != "c2" {
		t.Errorf("customer = %+v", got)
	}
}

func TestEventsResource(t *testing.T) {
	f := newFixture(t, fixtureRoute{method: http.MethodGet, path: "/events", status: 200,
		body: `{"data":[{"id":1281,"type":"thread.reopened","resource_type":"thread","resource_id":"t1","actor_name":null,"data":{"status":"open"},"created_at":"2026-01-01T00:00:00Z"}],"pagination":{"limit":100,"has_more":true,"next_cursor":1281}}`})

	got, err := f.client.Events.List(context.Background(), EventListParams{
		After: ptr(int64(1280)), Type: ptr(FeedEventThreadReopened), Limit: ptr(100),
	})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	f.assertLast(t, http.MethodGet, "/events", url.Values{"after": {"1280"}, "type": {"thread.reopened"}, "limit": {"100"}}, "")
	if got.Data[0].ID != 1281 || !got.Pagination.HasMore || got.Pagination.NextCursor != 1281 {
		t.Errorf("events = %+v", got)
	}
}
