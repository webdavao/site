package mail

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestResendClientReplyToScheduledAndIdempotency(t *testing.T) {
	type captured struct {
		Method         string
		Path           string
		IdempotencyKey string
		Body           map[string]any
	}
	var calls []captured

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		calls = append(calls, captured{
			Method:         r.Method,
			Path:           r.URL.Path,
			IdempotencyKey: r.Header.Get("Idempotency-Key"),
			Body:           body,
		})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/audiences/aud_1/contacts":
			_, _ = w.Write([]byte(`{"id":"ct_1"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/emails":
			_, _ = w.Write([]byte(`{"id":"em_1"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/broadcasts":
			_, _ = w.Write([]byte(`{"id":"bc_1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/broadcasts/bc_1":
			_, _ = w.Write([]byte(`{"id":"bc_1","name":"issue-01","status":"scheduled","scheduled_at":"2027-01-10T00:00:00Z"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/broadcasts/bc_1/send":
			_, _ = w.Write([]byte(`{"id":"bc_1"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	client := NewResendClient("re_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	contactID, err := client.AddAudienceContact(ctx, "aud_1", "to@example.org", "idem-contact-1")
	if err != nil || contactID != "ct_1" {
		t.Fatalf("AddAudienceContact = (%q, %v)", contactID, err)
	}

	id, err := client.SendEmail(ctx, EmailRequest{
		From:           "from@example.org",
		To:             "to@example.org",
		ReplyTo:        "reply@example.org",
		Subject:        "Hello",
		HTML:           "<p>Hi</p>",
		Text:           "Hi",
		IdempotencyKey: "idem-email-1",
	})
	if err != nil || id != "em_1" {
		t.Fatalf("SendEmail = (%q, %v)", id, err)
	}

	bcID, err := client.CreateBroadcast(ctx, BroadcastRequest{
		AudienceID:     "aud_1",
		From:           "from@example.org",
		ReplyTo:        "reply@example.org",
		Subject:        "Issue #1",
		HTML:           "<p>Issue</p>",
		Text:           "Issue",
		Name:           "issue-01",
		ScheduledAt:    "2027-01-10T00:00:00Z",
		IdempotencyKey: "idem-bc-create",
	})
	if err != nil || bcID != "bc_1" {
		t.Fatalf("CreateBroadcast = (%q, %v)", bcID, err)
	}

	status, err := client.GetBroadcast(ctx, "bc_1")
	if err != nil {
		t.Fatalf("GetBroadcast err = %v", err)
	}
	if status.ID != "bc_1" || status.Status != "scheduled" || status.ScheduledAt != "2027-01-10T00:00:00Z" {
		t.Fatalf("unexpected BroadcastStatus: %+v", status)
	}

	if err := client.SendBroadcast(ctx, "bc_1", "idem-bc-send"); err != nil {
		t.Fatalf("SendBroadcast err = %v", err)
	}

	if len(calls) != 5 {
		t.Fatalf("expected 5 calls, got %d", len(calls))
	}

	if calls[0].IdempotencyKey != "idem-contact-1" || calls[0].Body["email"] != "to@example.org" || calls[0].Body["unsubscribed"] != false {
		t.Fatalf("AddAudienceContact call mismatch: %+v", calls[0])
	}
	if calls[1].IdempotencyKey != "idem-email-1" || calls[1].Body["reply_to"] != "reply@example.org" {
		t.Fatalf("SendEmail call mismatch: %+v", calls[1])
	}
	if calls[2].IdempotencyKey != "idem-bc-create" || calls[2].Body["reply_to"] != "reply@example.org" || calls[2].Body["scheduled_at"] != "2027-01-10T00:00:00Z" {
		t.Fatalf("CreateBroadcast call mismatch: %+v", calls[2])
	}
	if calls[3].Method != http.MethodGet || calls[3].Path != "/broadcasts/bc_1" || calls[3].IdempotencyKey != "" {
		t.Fatalf("GetBroadcast call mismatch: %+v", calls[3])
	}
	if calls[4].IdempotencyKey != "idem-bc-send" {
		t.Fatalf("SendBroadcast call mismatch: %+v", calls[4])
	}
}
