package supdesk

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestComputeWebhookSignature(t *testing.T) {
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write([]byte("payload"))
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	got := ComputeWebhookSignature([]byte("payload"), "secret")
	if got != expected {
		t.Errorf("ComputeWebhookSignature() = %q, want %q", got, expected)
	}
	if len(got) != len("sha256=")+64 {
		t.Errorf("signature length = %d", len(got))
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	payload := []byte(`{"event":"post.created","timestamp":"2026-01-01T00:00:00Z","project_id":"p1","data":{}}`)
	sig := ComputeWebhookSignature(payload, "secret")

	tests := []struct {
		name      string
		payload   []byte
		signature string
		secret    string
		want      bool
	}{
		{"valid", payload, sig, "secret", true},
		{"tampered payload", []byte(`{"event":"post.deleted",`), sig, "secret", false},
		{"wrong secret", payload, sig, "other", false},
		{"uppercase header prefix", payload, "SHA256=" + sig[len("sha256="):], "secret", true},
		{"uppercase hex digest", payload, "sha256=" + strings.ToUpper(sig[len("sha256="):]), "secret", true},
		{"missing prefix", payload, sig[len("sha256="):], "secret", false},
		{"wrong algorithm", payload, "md5=" + sig[len("sha256="):], "secret", false},
		{"non-hex digest", payload, "sha256=zzzz", "secret", false},
		{"truncated digest", payload, sig[:len("sha256=")+10], "secret", false},
		{"empty signature", payload, "", "secret", false},
		{"empty secret", payload, sig, "", false},
		{"whitespace around header", payload, "  " + sig + "  ", "secret", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := VerifyWebhookSignature(tt.payload, tt.signature, tt.secret)
			if err != nil {
				t.Fatalf("VerifyWebhookSignature: %v", err)
			}
			if got != tt.want {
				t.Errorf("VerifyWebhookSignature() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConstructEvent(t *testing.T) {
	payload := []byte(`{"event":"waitlist_signup.joined","timestamp":"2026-01-01T00:00:00Z","project_id":"proj-1","data":{"id":"s1"}}`)
	sig := ComputeWebhookSignature(payload, "secret")

	ev, err := ConstructEvent(payload, sig, "secret")
	if err != nil {
		t.Fatalf("ConstructEvent: %v", err)
	}
	if ev.Event != EventWaitlistSignupJoined {
		t.Errorf("Event = %q", ev.Event)
	}
	if ev.ProjectID != "proj-1" {
		t.Errorf("ProjectID = %q", ev.ProjectID)
	}
	if ev.Timestamp != "2026-01-01T00:00:00Z" {
		t.Errorf("Timestamp = %q", ev.Timestamp)
	}
	var data map[string]any
	if err := json.Unmarshal(ev.Data, &data); err != nil {
		t.Fatalf("unmarshal Data: %v", err)
	}
	if data["id"] != "s1" {
		t.Errorf("data = %v", data)
	}
}

func TestConstructEventBadSignature(t *testing.T) {
	payload := []byte(`{"event":"post.created"}`)

	_, err := ConstructEvent(payload, "sha256=0000000000000000000000000000000000000000000000000000000000000000", "secret")
	if !errors.Is(err, ErrSignatureVerification) {
		t.Errorf("ConstructEvent err = %v, want ErrSignatureVerification", err)
	}
	var sigErr *SignatureError
	if !errors.As(err, &sigErr) {
		t.Errorf("err = %T, want *SignatureError", err)
	}
}

func TestConstructEventInvalidJSON(t *testing.T) {
	payload := []byte(`{"event":`) // valid signature, invalid JSON
	sig := ComputeWebhookSignature(payload, "secret")

	_, err := ConstructEvent(payload, sig, "secret")
	if !errors.Is(err, ErrSignatureVerification) {
		t.Errorf("ConstructEvent err = %v, want ErrSignatureVerification", err)
	}
}

func TestParseSignatureHeader(t *testing.T) {
	if got := parseSignatureHeader(""); got != "" {
		t.Errorf("empty header = %q", got)
	}
	if got := parseSignatureHeader("sha256="); got != "" {
		t.Errorf("empty digest = %q", got)
	}
	if got := parseSignatureHeader("sha256=ABCDEF"); got != "abcdef" {
		t.Errorf("lowercasing = %q", got)
	}
	if got := parseSignatureHeader("  sha256=abc  "); got != "abc" {
		t.Errorf("trim = %q", got)
	}
}
