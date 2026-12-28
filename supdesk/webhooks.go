package supdesk

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// SignatureHeader is the header SupDesk signs every webhook delivery with.
	SignatureHeader = "X-SupDesk-Signature"
	// SignatureV2Header signs the delivery timestamp as well as the body.
	SignatureV2Header = "X-SupDesk-Signature-V2"
	// TimestampHeader is when the delivery was sent, in Unix seconds.
	TimestampHeader = "X-SupDesk-Timestamp"
	// EventIDHeader carries the same value as WebhookEvent.ID.
	EventIDHeader = "X-SupDesk-Event-Id"

	// DefaultWebhookTolerance is how long a V2 delivery stays valid.
	DefaultWebhookTolerance = 5 * time.Minute
)

// EventType is a SupDesk webhook event name.
type EventType string

// Every event type SupDesk documents.
const (
	EventPostCreated           EventType = "post.created"
	EventPostUpdated           EventType = "post.updated"
	EventPostDeleted           EventType = "post.deleted"
	EventPostStatusChanged     EventType = "post.status_changed"
	EventPostMerged            EventType = "post.merged"
	EventCommentCreated        EventType = "comment.created"
	EventCommentUpdated        EventType = "comment.updated"
	EventCommentDeleted        EventType = "comment.deleted"
	EventMessageCreated        EventType = "message.created"
	EventMessageUpdated        EventType = "message.updated"
	EventMessageDeleted        EventType = "message.deleted"
	EventBetaFeedbackCreated   EventType = "beta_feedback.created"
	EventBetaFeedbackDeleted   EventType = "beta_feedback.deleted"
	EventWaitlistSignupCreated EventType = "waitlist_signup.created"
	EventWaitlistSignupInvited EventType = "waitlist_signup.invited"
	EventWaitlistSignupJoined  EventType = "waitlist_signup.joined"
	EventCSATSurveyCompleted   EventType = "csat_survey.completed"
)

// WebhookEvent is a verified SupDesk webhook delivery.
//
// SupDesk does not publish per-event data schemas, so Data stays raw JSON —
// annotated rather than invented. Unmarshal it yourself at the call site.
type WebhookEvent struct {
	// ID is the same on every retry of a delivery, so use it to drop duplicates.
	ID        string          `json:"id"`
	Event     EventType       `json:"event"`
	Timestamp string          `json:"timestamp"`
	ProjectID string          `json:"project_id"`
	Data      json.RawMessage `json:"data"`
}

// ComputeWebhookSignature computes the signature SupDesk would send for a
// payload. Exported mainly for building test fixtures; verification should go
// through VerifyWebhookSignature, which compares in constant time.
func ComputeWebhookSignature(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

// VerifyWebhookSignature verifies a webhook signature against the raw payload
// bytes. Returns false — never an error — for any invalid signature, including
// a malformed header or an empty secret.
//
// payload MUST be the exact bytes SupDesk sent. Re-serializing a parsed object
// will not match: JSON round-trips do not reproduce the original whitespace or
// key order.
func VerifyWebhookSignature(payload []byte, signature, secret string) (bool, error) {
	provided := parseSignatureHeader(signature)
	if provided == "" || secret == "" {
		return false, nil
	}

	expected := ComputeWebhookSignature(payload, secret)
	return hmac.Equal([]byte(expected[len("sha256="):]), []byte(provided)), nil
}

// ConstructEvent verifies a payload and parses it into a WebhookEvent.
func ConstructEvent(payload []byte, signature, secret string) (*WebhookEvent, error) {
	ok, err := VerifyWebhookSignature(payload, signature, secret)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, &SignatureError{
			Message: "supdesk: webhook signature does not match the payload. Make sure you are " +
				"passing the raw request body — a re-serialized JSON object will never verify.",
		}
	}

	return parseWebhookEvent(payload)
}

// VerifyWebhookSignatureV2 verifies a V2 signature, which also covers the
// delivery timestamp. It returns false for a bad signature or a timestamp more
// than tolerance from now; pass DefaultWebhookTolerance unless you have a reason
// not to.
//
// Prefer it over VerifyWebhookSignature: the original signature covers only the
// body, so a captured delivery stays valid forever.
func VerifyWebhookSignatureV2(payload []byte, signature, timestamp, secret string, tolerance time.Duration) bool {
	seconds, err := strconv.ParseUint(timestamp, 10, 62)
	if err != nil {
		return false
	}
	age := time.Since(time.Unix(int64(seconds), 0))
	if age > tolerance || age < -tolerance {
		return false
	}

	signed := append([]byte(timestamp+"."), payload...)
	ok, _ := VerifyWebhookSignature(signed, signature, secret)
	return ok
}

// ConstructEventV2 verifies a payload against the V2 signature and timestamp in
// header, using DefaultWebhookTolerance, and parses it into a WebhookEvent.
func ConstructEventV2(payload []byte, header http.Header, secret string) (*WebhookEvent, error) {
	if !VerifyWebhookSignatureV2(payload, header.Get(SignatureV2Header), header.Get(TimestampHeader), secret, DefaultWebhookTolerance) {
		return nil, &SignatureError{
			Message: "supdesk: webhook V2 signature does not match the payload and timestamp, or the " +
				"delivery is too old. Make sure you are passing the raw request body.",
		}
	}
	return parseWebhookEvent(payload)
}

func parseWebhookEvent(payload []byte) (*WebhookEvent, error) {
	var ev WebhookEvent
	if err := json.Unmarshal(payload, &ev); err != nil {
		return nil, &SignatureError{
			Message: "supdesk: webhook payload passed signature verification but is not valid JSON.",
		}
	}
	return &ev, nil
}

// parseSignatureHeader extracts the hex digest from a `sha256=…` header value,
// returning "" for anything malformed or missing.
func parseSignatureHeader(signature string) string {
	trimmed := strings.TrimSpace(signature)
	const prefix = "sha256="
	if len(trimmed) < len(prefix) || !strings.EqualFold(trimmed[:len(prefix)], prefix) {
		return ""
	}

	digest := strings.ToLower(trimmed[len(prefix):])
	if digest == "" {
		return ""
	}
	for _, r := range digest {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return ""
		}
	}
	return digest
}
