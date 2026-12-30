package supdesk

import (
	"context"
	"net/http"
)

// Customer is someone who contacts you.
type Customer struct {
	ID        string  `json:"id"`
	Email     string  `json:"email"`
	Name      *string `json:"name"`
	CreatedAt string  `json:"created_at"`
	// PrimaryCustomerID is set when this customer is linked to another as the
	// same person.
	PrimaryCustomerID *string `json:"primary_customer_id"`
}

// LinkedCustomer is a customer linked to another as the same person.
type LinkedCustomer struct {
	ID    string  `json:"id"`
	Email string  `json:"email"`
	Name  *string `json:"name"`
}

// CustomerWithLinks is a customer fetched by id or updated, which includes the
// customers linked to it.
type CustomerWithLinks struct {
	Customer
	LinkedCustomers []LinkedCustomer `json:"linked_customers"`
}

// CustomerListParams are the query parameters for GET /customers.
type CustomerListParams struct {
	PaginationParams
	// Q searches name and email.
	Q *string `url:"q,omitempty"`
}

// CustomerCreateParams are the parameters for POST /customers.
type CustomerCreateParams struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

// CustomerUpdateParams are the parameters for PATCH /customers/:id.
type CustomerUpdateParams struct {
	// Name is cleared by a pointer to "".
	Name *string `json:"name,omitempty"`
	// PrimaryCustomerID links this customer to another as the same person. Use
	// Unlink to undo it.
	PrimaryCustomerID *string `json:"primary_customer_id,omitempty"`
}

// CustomersResource wraps the /customers endpoints, which are available
// whichever features the project has on.
type CustomersResource struct {
	client *Client
}

// List fetches GET /customers — auto-paging.
func (r *CustomersResource) List(ctx context.Context, params CustomerListParams, opts ...CallOption) (*Page[Customer], error) {
	return listPage[Customer](r.client, ctx, "/customers", params, opts...)
}

// Get fetches GET /customers/:id.
func (r *CustomersResource) Get(ctx context.Context, id string, opts ...CallOption) (*CustomerWithLinks, error) {
	var out CustomerWithLinks
	if err := r.client.unwrap(ctx, http.MethodGet, "/customers/"+encodePathSegment(id), nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create posts POST /customers. Returns the existing customer when the email is
// already known.
func (r *CustomersResource) Create(ctx context.Context, params CustomerCreateParams, opts ...CallOption) (*Customer, error) {
	var out Customer
	if err := r.client.unwrap(ctx, http.MethodPost, "/customers", nil, params, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update patches PATCH /customers/:id — rename, or link to another customer as
// the same person.
func (r *CustomersResource) Update(ctx context.Context, id string, params CustomerUpdateParams, opts ...CallOption) (*CustomerWithLinks, error) {
	return r.patch(ctx, id, params, opts...)
}

// Unlink patches PATCH /customers/:id so the customer is no longer treated as
// the same person as another.
func (r *CustomersResource) Unlink(ctx context.Context, id string, opts ...CallOption) (*CustomerWithLinks, error) {
	return r.patch(ctx, id, map[string]any{"primary_customer_id": nil}, opts...)
}

func (r *CustomersResource) patch(ctx context.Context, id string, body any, opts ...CallOption) (*CustomerWithLinks, error) {
	var out CustomerWithLinks
	if err := r.client.unwrap(ctx, http.MethodPatch, "/customers/"+encodePathSegment(id), nil, body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete removes DELETE /customers/:id. Needs a key with the admin scope.
//
// It also deletes the customer's threads, posts and satisfaction ratings. To
// stop grouping two customers, use Unlink instead.
func (r *CustomersResource) Delete(ctx context.Context, id string, opts ...CallOption) error {
	return r.client.empty(ctx, http.MethodDelete, "/customers/"+encodePathSegment(id), nil, opts...)
}
