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
