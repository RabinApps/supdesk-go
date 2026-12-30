package supdesk

import (
	"context"
	"net/http"
)

// Values of BetaProgram.Status.
const (
	BetaProgramStatusDraft  = "draft"
	BetaProgramStatusActive = "active"
	BetaProgramStatusClosed = "closed"
)

// Values of BetaTester.Status.
const (
	BetaTesterStatusInvited  = "invited"
	BetaTesterStatusJoined   = "joined"
	BetaTesterStatusDeclined = "declined"
	BetaTesterStatusRevoked  = "revoked"
)

// BetaProgram is a beta program.
type BetaProgram struct {
	ID                 string  `json:"id"`
	ProjectID          string  `json:"project_id"`
	Name               string  `json:"name"`
	Version            string  `json:"version"`
	Slug               string  `json:"slug"`
	Summary            string  `json:"summary"`
	AccessURL          string  `json:"access_url"`
	AccessInstructions string  `json:"access_instructions"`
	Status             string  `json:"status"`
	AllowPublicSignup  bool    `json:"allow_public_signup"`
	FeedbackDeadline   *string `json:"feedback_deadline"`
	CreatedAt          string  `json:"created_at"`
}

// BetaTester is a tester enrolled in a beta program.
type BetaTester struct {
	ID            string  `json:"id"`
	BetaProgramID string  `json:"beta_program_id"`
	Email         string  `json:"email"`
	Token         string  `json:"token"`
	Source        string  `json:"source"`
	Status        string  `json:"status"`
	EndUserID     *string `json:"end_user_id"`
	InvitedAt     *string `json:"invited_at"`
	JoinedAt      *string `json:"joined_at"`
}

// BetaProgramListParams are the query parameters for GET /beta/programs.
type BetaProgramListParams struct {
	PaginationParams
	Status *string `url:"status,omitempty"`
}

// BetaProgramCreateParams are the parameters for POST /beta/programs.
type BetaProgramCreateParams struct {
	Name               string `json:"name"`
	Version            string `json:"version,omitempty"`
	Summary            string `json:"summary,omitempty"`
	AccessURL          string `json:"access_url,omitempty"`
	AccessInstructions string `json:"access_instructions,omitempty"`
	Status             string `json:"status,omitempty"`
	AllowPublicSignup  *bool  `json:"allow_public_signup,omitempty"`
	FeedbackDeadline   string `json:"feedback_deadline,omitempty"`
}

// BetaProgramUpdateParams are the parameters for PATCH /beta/programs/:id.
// Every field is optional. A pointer to "" clears a pointer text field.
type BetaProgramUpdateParams struct {
	Name               string  `json:"name,omitempty"`
	Version            *string `json:"version,omitempty"`
	Summary            *string `json:"summary,omitempty"`
	AccessURL          *string `json:"access_url,omitempty"`
	AccessInstructions *string `json:"access_instructions,omitempty"`
	Status             string  `json:"status,omitempty"`
	AllowPublicSignup  *bool   `json:"allow_public_signup,omitempty"`
	FeedbackDeadline   *string `json:"feedback_deadline,omitempty"`
}

// BetaTesterListParams are the query parameters for GET
// /beta/programs/:programId/testers.
type BetaTesterListParams struct {
	PaginationParams
	Status *string `url:"status,omitempty"`
}

// BetaTesterCreateParams are the parameters for POST
// /beta/programs/:programId/testers.
type BetaTesterCreateParams struct {
	Email string `json:"email"`
}

// BetaProgramsResource wraps the /beta/programs endpoints.
type BetaProgramsResource struct {
	client *Client
}

// List fetches GET /beta/programs — auto-paging.
func (r *BetaProgramsResource) List(ctx context.Context, params BetaProgramListParams, opts ...CallOption) (*Page[BetaProgram], error) {
	return listPage[BetaProgram](r.client, ctx, "/beta/programs", params, opts...)
}

// Get fetches GET /beta/programs/:id.
func (r *BetaProgramsResource) Get(ctx context.Context, id string, opts ...CallOption) (*BetaProgram, error) {
	var out BetaProgram
	if err := r.client.unwrap(ctx, http.MethodGet, "/beta/programs/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /beta/programs.
func (r *BetaProgramsResource) Create(ctx context.Context, params BetaProgramCreateParams, opts ...CallOption) (*BetaProgram, error) {
	var out BetaProgram
	if err := r.client.unwrap(ctx, http.MethodPost, "/beta/programs", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /beta/programs/:id.
func (r *BetaProgramsResource) Update(ctx context.Context, id string, params BetaProgramUpdateParams, opts ...CallOption) (*BetaProgram, error) {
	var out BetaProgram
	if err := r.client.unwrap(ctx, http.MethodPatch, "/beta/programs/"+encodePathSegment(id), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /beta/programs/:id.
func (r *BetaProgramsResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/beta/programs/"+encodePathSegment(id), nil, opts...)
}

// BetaTestersResource wraps the /beta/programs/:programId/testers endpoints.
// Testers are nested under a program, so every method takes the program id
// first. There is no documented update endpoint for testers.
type BetaTestersResource struct {
	client *Client
}

func (r *BetaTestersResource) path(programID string) string {
	return "/beta/programs/" + encodePathSegment(programID) + "/testers"
}

// List fetches GET /beta/programs/:programId/testers — auto-paging.
func (r *BetaTestersResource) List(ctx context.Context, programID string, params BetaTesterListParams, opts ...CallOption) (*Page[BetaTester], error) {
	return listPage[BetaTester](r.client, ctx, r.path(programID), params, opts...)
}

// Get fetches GET /beta/programs/:programId/testers/:id.
func (r *BetaTestersResource) Get(ctx context.Context, programID, id string, opts ...CallOption) (*BetaTester, error) {
	var out BetaTester
	if err := r.client.unwrap(ctx, http.MethodGet, r.path(programID)+"/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /beta/programs/:programId/testers.
func (r *BetaTestersResource) Create(ctx context.Context, programID string, params BetaTesterCreateParams, opts ...CallOption) (*BetaTester, error) {
	var out BetaTester
	if err := r.client.unwrap(ctx, http.MethodPost, r.path(programID), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /beta/programs/:programId/testers/:id.
func (r *BetaTestersResource) Delete(ctx context.Context, programID, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, r.path(programID)+"/"+encodePathSegment(id), nil, opts...)
}

// BetaResource groups the beta programs and testers resources.
type BetaResource struct {
	Programs *BetaProgramsResource
	Testers  *BetaTestersResource
}
