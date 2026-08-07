package supdesk

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// SignatureHeader is the header SupDesk signs every webhook delivery with.
const SignatureHeader = "X-SupDesk-Signature"

// EventType is a SupDesk webhook event name.
type EventType string

// Every event type SupDesk documents.
const (
	EventPostCreated           EventType = "post.created"
	EventPostUpdated           EventType = "post.updated"
	EventPostDeleted           EventType = "post.deleted"
	EventPostStatusChanged     EventType = "post.status_changed"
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
