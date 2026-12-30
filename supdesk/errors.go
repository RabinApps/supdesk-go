package supdesk

import (
	"errors"
	"fmt"
	"net/http"
)

// Sentinel errors surfaced by this library. Use errors.Is to match them.
var (
	// ErrConfiguration is returned when the client is constructed with
	// unusable options, such as a missing API key.
	ErrConfiguration = errors.New("supdesk: invalid configuration")
	// ErrSignatureVerification is returned when a webhook payload does not
	// match its signature.
	ErrSignatureVerification = errors.New("supdesk: webhook signature verification failed")
	// ErrNoNextPage is returned by Page.Next when there is no next page.
	ErrNoNextPage = errors.New("supdesk: no next page: this is the last page of results")
)

// ErrorCode is the machine-readable code from the SupDesk error envelope.
//
// Note that limit_reached and rate_limited share HTTP 429, which is why
// dispatch happens on the code and only falls back to the status.
type ErrorCode string

const (
	CodeInvalidRequest ErrorCode = "invalid_request"
	CodeUnauthorized   ErrorCode = "unauthorized"
	// CodeForbidden means the API key lacks the read, write or admin scope the
	// request needs. A 403 from a proxy or WAF does not carry it.
	CodeForbidden ErrorCode = "forbidden"
	CodeNotFound  ErrorCode = "not_found"
	// CodeConflict means another API key holds the thread's claim, or a request
	// with the same idempotency key is still being processed.
	CodeConflict ErrorCode = "conflict"
	// CodePreconditionFailed means the record changed since you read it, so the
	// WithIfMatch update was not applied.
	CodePreconditionFailed ErrorCode = "precondition_failed"
	CodeLimitReached       ErrorCode = "limit_reached"
	CodeRateLimited        ErrorCode = "rate_limited"
	CodeInternalError      ErrorCode = "internal_error"
)

// ErrorDetail is one field-level validation problem.
type ErrorDetail struct {
	// Field is the dotted path of the offending field, or "" for the body as a
	// whole.
	Field   string `json:"field"`
	Message string `json:"message"`
}

// APIError represents a non-2xx response from the SupDesk API.
//
// The Code field is the authoritative discriminator: both 429 codes share a
// status but mean very different things, so consumers should branch on Code
// first and use Status as a fallback for undocumented responses.
type APIError struct {
	// Status is the HTTP status code.
	Status int
	// Code is the machine-readable code from the response envelope.
	Code ErrorCode
	// Message is the human-readable message from the response envelope.
	Message string
	// Details lists every invalid field on a validation failure.
	Details []ErrorDetail
	// RequestID is opportunistic — SupDesk does not document a request-id
	// header. Populated from x-request-id / x-supdesk-request-id when present.
	RequestID string
	// Body is the raw response body.
	Body []byte
	// Header is the response header set.
	Header http.Header
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("supdesk: %s (status %d, code %s)", e.Message, e.Status, e.Code)
	}
	return fmt.Sprintf("supdesk: %s (status %d)", e.Message, e.Status)
}

// ConnectionError is returned when a request never produced a response (DNS
// failure, socket reset, TLS error, …). It is retryable.
type ConnectionError struct {
	Err error
}

func (e *ConnectionError) Error() string {
	return fmt.Sprintf("supdesk: could not reach the SupDesk API: %v", e.Err)
}

func (e *ConnectionError) Unwrap() error { return e.Err }

// TimeoutError is returned when the configured request timeout elapsed.
// Timeouts are surfaced, not retried: the caller chose the deadline, and
// silently spending it several times over defeats the point.
type TimeoutError struct {
	Err error
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("supdesk: request timed out: %v", e.Err)
}

func (e *TimeoutError) Unwrap() error { return e.Err }

// RequestTooLargeError is returned client-side when the serialized request
// body exceeds SupDesk's documented 1 MB cap, so the failure names the real
// problem instead of arriving as an opaque proxy error after the bytes have
// already gone over the wire.
type RequestTooLargeError struct {
	Size  int
	Limit int
}

func (e *RequestTooLargeError) Error() string {
	return fmt.Sprintf("supdesk: request body is %d bytes, which exceeds the %d byte API limit", e.Size, e.Limit)
}

// SignatureError is returned when a webhook payload did not match its
// signature, or when a verified payload is not valid JSON.
type SignatureError struct {
	Message string
}

func (e *SignatureError) Error() string { return e.Message }

func (e *SignatureError) Is(target error) bool { return target == ErrSignatureVerification }

// createAPIError builds an APIError from a response, mirroring the fallback
// rules of the Node SDK: the message falls back to something actionable when
// the envelope omits it, and the code is preserved verbatim even when it is
// not one of the documented values.
func createAPIError(status int, code, message string, header http.Header, body []byte) *APIError {
	if message == "" {
		message = fmt.Sprintf("SupDesk API request failed with status %d.", status)
	}
	requestID := header.Get("x-request-id")
	if requestID == "" {
		requestID = header.Get("x-supdesk-request-id")
	}
	return &APIError{
		Status:    status,
		Code:      ErrorCode(code),
		Message:   message,
		RequestID: requestID,
		Body:      body,
		Header:    header.Clone(),
	}
}

// AsAPIError unwraps err looking for an *APIError.
func AsAPIError(err error) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr, true
	}
	return nil, false
}

// IsCode reports whether err is an *APIError carrying the given code.
func IsCode(err error, code ErrorCode) bool {
	apiErr, ok := AsAPIError(err)
	return ok && apiErr.Code == code
}

// IsRetryable reports whether an error would be retried by the client
// regardless of HTTP method.
func IsRetryable(err error) bool {
	var connErr *ConnectionError
	if errors.As(err, &connErr) {
		return true
	}
	apiErr, ok := AsAPIError(err)
	if !ok {
		return false
	}
	if apiErr.Code == CodeLimitReached {
		return false
	}
	return apiErr.Status == http.StatusTooManyRequests ||
		apiErr.Status == http.StatusRequestTimeout ||
		apiErr.Status >= 500
}
