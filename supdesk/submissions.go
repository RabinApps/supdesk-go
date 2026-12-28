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
	PostStatusBacklog    PostStatus = "backlog"
	PostStatusOpen       PostStatus = "open"
	PostStatusPlanned    PostStatus = "planned"
	PostStatusInProgress PostStatus = "in_progress"
	PostStatusDone       PostStatus = "done"
)

// ModerationStatus is where a post sits in spam moderation.
//
// Every post created through the API runs the same spam assessment as a
// portal submission. A held post triggers no notifications and waits in
// Spam & moderation in the console for a team member.
type ModerationStatus string

const (
	ModerationStatusPublished ModerationStatus = "published"
	ModerationStatusPending   ModerationStatus = "pending"
	ModerationStatusSpam      ModerationStatus = "spam"
)

// Locale is a locale SupDesk accepts for end-user notification emails and
// content.
//
// Changelog entries accept more languages than notification emails do; the
// constants in the second group below are valid only there.
type Locale string

const (
	LocaleEN Locale = "en"
	LocaleAR Locale = "ar"
	LocaleDE Locale = "de"
	LocaleES Locale = "es"
	LocaleFR Locale = "fr"
	LocaleHE Locale = "he"
	LocaleHI Locale = "hi"
	LocaleIT Locale = "it"
	LocaleJA Locale = "ja"
	LocaleRU Locale = "ru"
	LocaleZH Locale = "zh"
)

// Locales accepted only by changelog entries.
const (
	LocaleCS   Locale = "cs"
	LocaleDA   Locale = "da"
	LocaleFI   Locale = "fi"
	LocaleID   Locale = "id"
	LocaleKO   Locale = "ko"
	LocaleNL   Locale = "nl"
	LocaleNO   Locale = "no"
	LocalePL   Locale = "pl"
	LocalePT   Locale = "pt"
	LocaleSV   Locale = "sv"
	LocaleTH   Locale = "th"
	LocaleTR   Locale = "tr"
	LocaleUK   Locale = "uk"
	LocaleVI   Locale = "vi"
	LocaleZHTW Locale = "zh-TW"
)

// DeviceParams describes the device of the end user a post is about. Up to 64
// characters each.
type DeviceParams struct {
	OS         string `json:"os,omitempty"`
	OSVersion  string `json:"osVersion,omitempty"`
	Model      string `json:"model,omitempty"`
	Browser    string `json:"browser,omitempty"`
	AppVersion string `json:"appVersion,omitempty"`
}

// DeviceContext is the device information stored with a post.
type DeviceContext struct {
	// Source is "web" or "api".
	Source string `json:"source"`
	DeviceParams
}

// PostUpdateParams are the fields a submission or feedback post can change. Set
// at least one.
type PostUpdateParams struct {
	Status *PostStatus `json:"status,omitempty"`
	// Title is at most 200 characters.
	Title *string `json:"title,omitempty"`
	// Body is cleared by a pointer to "".
	Body *string `json:"body,omitempty"`
	// IsPrivate hides the post from your public portal.
	IsPrivate *bool `json:"is_private,omitempty"`
}

// Submission is a bug report or feature request.
type Submission struct {
	ID               string           `json:"id"`
	Type             SubmissionType   `json:"type"`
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
	Device *DeviceParams  `json:"device,omitempty"`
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

// Create posts POST /submissions. Counts against the monthly submission
// quota.
func (r *SubmissionsResource) Create(ctx context.Context, params SubmissionsCreateParams, opts ...CallOption) (*Submission, error) {
	var out Submission
	if err := r.client.unwrap(ctx, http.MethodPost, "/submissions", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /submissions/:id — move it along the board, retitle it, or make
// it private.
func (r *SubmissionsResource) Update(ctx context.Context, id string, params PostUpdateParams, opts ...CallOption) (*Submission, error) {
	var out Submission
	if err := r.client.unwrap(ctx, http.MethodPatch, "/submissions/"+encodePathSegment(id), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /submissions/:id — permanent, with its votes and comments.
// Needs a key with the admin scope.
func (r *SubmissionsResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/submissions/"+encodePathSegment(id), nil, opts...)
}
