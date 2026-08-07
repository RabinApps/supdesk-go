package supdesk

import (
	"context"
	"net/http"
)

// WaitlistStatus is the status of a waitlist signup.
type WaitlistStatus string

const (
	WaitlistStatusWaiting WaitlistStatus = "waiting"
	WaitlistStatusInvited WaitlistStatus = "invited"
	WaitlistStatusJoined  WaitlistStatus = "joined"
)

// WaitlistSignup is a waitlist signup.
type WaitlistSignup struct {
	ID            string         `json:"id"`
	Email         string         `json:"email"`
	Status        WaitlistStatus `json:"status"`
	Position      *int           `json:"position"`
	ReferralCount int            `json:"referral_count"`
	ReferralCode  string         `json:"referral_code"`
	Token         string         `json:"token"`
	Source        string         `json:"source"`
	CreatedAt     string         `json:"created_at"`
	InvitedAt     *string        `json:"invited_at"`
	JoinedAt      *string        `json:"joined_at"`
}

// WaitlistListParams are the query parameters for GET /waitlist/signups.
type WaitlistListParams struct {
	PaginationParams
	Search *string         `url:"search,omitempty"`
	Status *WaitlistStatus `url:"status,omitempty"`
}

// WaitlistCreateParams are the parameters for POST /waitlist/signups.
type WaitlistCreateParams struct {
	Email        string `json:"email"`
	ReferralCode string `json:"referral_code,omitempty"`
}

// WaitlistUpdateParams are the parameters for PATCH /waitlist/signups/:id —
// moves a signup between waiting/invited/joined.
type WaitlistUpdateParams struct {
	Status WaitlistStatus `json:"status"`
}

// WaitlistResource wraps the /waitlist/signups endpoints. Signups are the only
// sub-resource, so the methods sit flat.
type WaitlistResource struct {
	client *Client
}

// List fetches GET /waitlist/signups — auto-paging. Note the default page size
// is 25 here, not 20.
func (r *WaitlistResource) List(ctx context.Context, params WaitlistListParams, opts ...CallOption) (*Page[WaitlistSignup], error) {
	return listPage[WaitlistSignup](r.client, ctx, "/waitlist/signups", params, opts...)
}

// Get fetches GET /waitlist/signups/:id.
func (r *WaitlistResource) Get(ctx context.Context, id string, opts ...CallOption) (*WaitlistSignup, error) {
	var out WaitlistSignup
	if err := r.client.unwrap(ctx, http.MethodGet, "/waitlist/signups/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /waitlist/signups. Requires a paid plan.
func (r *WaitlistResource) Create(ctx context.Context, params WaitlistCreateParams, opts ...CallOption) (*WaitlistSignup, error) {
	var out WaitlistSignup
	if err := r.client.unwrap(ctx, http.MethodPost, "/waitlist/signups", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /waitlist/signups/:id. Requires a paid plan.
func (r *WaitlistResource) Update(ctx context.Context, id string, params WaitlistUpdateParams, opts ...CallOption) (*WaitlistSignup, error) {
	var out WaitlistSignup
	if err := r.client.unwrap(ctx, http.MethodPatch, "/waitlist/signups/"+encodePathSegment(id), nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /waitlist/signups/:id. Requires a paid plan.
func (r *WaitlistResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/waitlist/signups/"+encodePathSegment(id), nil, opts...)
}
