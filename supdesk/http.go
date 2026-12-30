package supdesk

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/rabinapps/supdesk-go/supdesk/internal/query"
	"github.com/rabinapps/supdesk-go/supdesk/internal/retry"
)

const (
	// DefaultBaseURL is the SupDesk API base URL.
	DefaultBaseURL = "https://api.supdesk.app/v1"
	// DefaultTimeout is the per-request timeout. Pass WithTimeout(0) to disable.
	DefaultTimeout = 30 * time.Second
	// MaxRequestBody is SupDesk's 1 MB maximum request size: decimal, not 1 MiB.
	MaxRequestBody = 1_000_000
)

// RequestTooLargeError constructor guard for the 1 MB cap.
func newRequestTooLargeError(size int) error {
	return &RequestTooLargeError{Size: size, Limit: MaxRequestBody}
}

// do is the only code path in the library that issues an HTTP request. It
// builds the request, applies the timeout, runs the retry loop, and decodes
// the response into out (decoded directly from the body, not the `data`
// envelope — use unwrap for resource methods).
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, out any, opts ...CallOption) error {
	call := c.callOptions(opts...)

	full := joinURL(c.baseURL, path)
	if len(query) > 0 {
		full += "?" + query.Encode()
	}

	headers := http.Header{}
	headers.Set("accept", "application/json")
	headers.Set("user-agent", c.userAgent)
	for k, vv := range c.defaultHeaders {
		for _, v := range vv {
			headers.Add(k, v)
		}
	}
	for k, vv := range call.Headers {
		for _, v := range vv {
			headers.Add(k, v)
		}
	}
	headers.Set("authorization", "Bearer "+c.apiKey)

	var bodyBytes []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("supdesk: marshal request body: %w", err)
		}
		if len(b) > MaxRequestBody {
			return newRequestTooLargeError(len(b))
		}
		bodyBytes = b
		headers.Set("content-type", "application/json")
	}

	timeout := c.timeout
	if call.Timeout > 0 {
		timeout = call.Timeout
	}

	reqCtx := ctx
	cancel := func() {}
	if timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, timeout)
	}
	defer cancel()

	// With a key the server replays the first response instead of repeating the
	// write, so the POST is safe to send again.
	retryUnsafe := c.retryUnsafeMethods || call.Headers.Get(idempotencyKeyHeader) != ""

	attempt := 0
	for {
		// A fresh reader per attempt: the previous one has been drained.
		var reader io.Reader
		if bodyBytes != nil {
			reader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(reqCtx, method, full, reader)
		if err != nil {
			return fmt.Errorf("supdesk: build request: %w", err)
		}
		req.Header = headers.Clone()

		resp, err := c.httpClient.Do(req)
		if err != nil {
			// Caller cancellation is theirs to observe — pass it through.
			if errors.Is(ctx.Err(), context.Canceled) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return ctx.Err()
			}
			if reqCtx.Err() == context.DeadlineExceeded {
				return &TimeoutError{Err: err}
			}
		}

		var callErr error
		if err != nil {
			callErr = &ConnectionError{Err: err}
		} else {
			callErr = c.processResponse(resp, out)
			_ = resp.Body.Close()
		}

		if callErr == nil {
			return nil
		}

		if !shouldRetry(callErr, method, attempt, c.maxRetries, retryUnsafe) {
			return callErr
		}

		var retryAfter time.Duration
		hasRetryAfter := false
		if apiErr, ok := AsAPIError(callErr); ok {
			retryAfter, hasRetryAfter = retry.ParseRetryAfter(apiErr.Header.Get("Retry-After"), time.Now())
		}

		if err := c.sleep(reqCtx, retry.BackoffDelay(attempt, retryAfter, hasRetryAfter, c.random)); err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				return ctx.Err()
			}
			return &TimeoutError{Err: err}
		}
		attempt++
	}
}

// processResponse turns an *http.Response into a decoded body or a typed
// error. A non-JSON error body must never surface as a JSON parse error: an
// HTML error page from a proxy should become an *APIError carrying the raw
// text, not a decode failure that hides the actual status.
func (c *Client) processResponse(resp *http.Response, out any) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return &ConnectionError{Err: err}
	}

	if resp.StatusCode == http.StatusNoContent || len(body) == 0 {
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		return createAPIError(resp.StatusCode, "", "", resp.Header, body)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out == nil {
			return nil
		}
		if err := json.Unmarshal(body, out); err != nil {
			return createAPIError(resp.StatusCode, string(CodeInternalError),
				"Expected a JSON response body but could not parse one.", resp.Header, body)
		}
		return nil
	}

	code, message := extractErrorEnvelope(body)
	apiErr := createAPIError(resp.StatusCode, code, message, resp.Header, body)
	apiErr.Details = extractErrorDetails(body)
	return apiErr
}

// unwrap issues a request and decodes the `data` envelope every SupDesk read
// wraps its payload in.
func (c *Client) unwrap(ctx context.Context, method, path string, query url.Values, body any, out any, opts ...CallOption) error {
	var envelope struct {
		Data json.RawMessage `json:"data"`
	}
	if err := c.do(ctx, method, path, query, body, &envelope, opts...); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if len(envelope.Data) == 0 {
		// No data payload — leave out at its zero value, mirroring the Node
		// SDK returning undefined for an empty 200 body.
		return nil
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		return createAPIError(http.StatusOK, string(CodeInternalError),
			"Expected a JSON response body but could not parse one.", nil, nil)
	}
	return nil
}

// empty issues a request that returns no content.
func (c *Client) empty(ctx context.Context, method, path string, body any, opts ...CallOption) error {
	return c.do(ctx, method, path, nil, body, nil, opts...)
}

// listPage fetches the first page of a list endpoint as an auto-paging Page.
// The caller's other query params (status, search, …) are preserved across
// page fetches via the captured base query.
func listPage[T any](c *Client, ctx context.Context, path string, params any, opts ...CallOption) (*Page[T], error) {
	base := query.ToQuery(params)

	fetch := func(ctx context.Context, limit, offset *int) (*PaginatedResponse[T], error) {
		q := cloneValues(base)
		if limit != nil {
			q.Set("limit", strconv.Itoa(*limit))
		}
		if offset != nil {
			q.Set("offset", strconv.Itoa(*offset))
		}
		var resp PaginatedResponse[T]
		if err := c.do(ctx, http.MethodGet, path, q, nil, &resp, opts...); err != nil {
			return nil, err
		}
		return &resp, nil
	}

	first, err := fetch(ctx, nil, nil)
	if err != nil {
		return nil, err
	}
	return newPage(first, fetch), nil
}

// Do issues a raw request against the API, decoding the full response body
// into out (no `data` unwrapping). Exposed for advanced use and for calling
// undocumented routes.
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body any, out any, opts ...CallOption) error {
	return c.do(ctx, method, path, query, body, out, opts...)
}

// extractErrorEnvelope pulls code/message out of a SupDesk error envelope.
// Malformed envelopes yield empty strings, so createAPIError's fallbacks kick
// in instead of a parse failure.
func extractErrorEnvelope(body []byte) (code, message string) {
	var parsed struct {
		Error struct {
			Code    *string `json:"code"`
			Message *string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", ""
	}
	if parsed.Error.Code != nil {
		code = *parsed.Error.Code
	}
	if parsed.Error.Message != nil {
		message = *parsed.Error.Message
	}
	return code, message
}

// extractErrorDetails pulls the field-level problems out of an error envelope.
// Parsed apart from the code and message, so a malformed list cannot hide them.
func extractErrorDetails(body []byte) []ErrorDetail {
	var parsed struct {
		Error struct {
			Details []ErrorDetail `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil
	}
	return parsed.Error.Details
}

// joinURL joins a base URL and a path with exactly one slash, so both
// `https://api.supdesk.app/v1` and `https://api.supdesk.app/v1/` behave the same.
func joinURL(baseURL, path string) string {
	return strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(path, "/")
}

// encodePathSegment percent-encodes a path segment. Ids come from the caller,
// so an id containing `/` or `?` must not be able to escape its segment and
// rewrite the route.
func encodePathSegment(segment string) string {
	return url.PathEscape(segment)
}

func cloneValues(v url.Values) url.Values {
	c := make(url.Values, len(v))
	for k, vv := range v {
		c[k] = append([]string(nil), vv...)
	}
	return c
}
