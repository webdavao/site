package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DefaultResendBaseURL is the production Resend API endpoint.
const DefaultResendBaseURL = "https://api.resend.com"

// EmailRequest captures parameters for sending a single email via Sender.SendEmail.
type EmailRequest struct {
	From           string
	To             string
	ReplyTo        string
	Subject        string
	HTML           string
	Text           string
	IdempotencyKey string
}

// BroadcastRequest captures parameters for creating a broadcast via Sender.CreateBroadcast.
type BroadcastRequest struct {
	AudienceID     string
	From           string
	ReplyTo        string
	Subject        string
	HTML           string
	Text           string
	Name           string
	ScheduledAt    string
	IdempotencyKey string
}

// BroadcastStatus summarizes the remote state of a Resend broadcast.
type BroadcastStatus struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	ScheduledAt string `json:"scheduled_at"`
	SentAt      string `json:"sent_at"`
}

// Sender defines the outbound email and audience management port.
type Sender interface {
	AddAudienceContact(ctx context.Context, audienceID, email, idempotencyKey string) (string, error)
	SendEmail(ctx context.Context, req EmailRequest) (string, error)
	CreateBroadcast(ctx context.Context, req BroadcastRequest) (string, error)
	GetBroadcast(ctx context.Context, broadcastID string) (BroadcastStatus, error)
	SendBroadcast(ctx context.Context, broadcastID, idempotencyKey string) error
}

// ResendOption customizes a ResendClient instance.
type ResendOption func(*ResendClient)

// WithBaseURL overrides the Resend API base URL (for example, to point at an httptest server).
func WithBaseURL(baseURL string) ResendOption {
	return func(c *ResendClient) {
		if trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/"); trimmed != "" {
			c.BaseURL = trimmed
		}
	}
}

// WithHTTPClient overrides the HTTP client used by ResendClient.
func WithHTTPClient(client *http.Client) ResendOption {
	return func(c *ResendClient) {
		if client != nil {
			c.HTTPClient = client
		}
	}
}

// ResendClient talks to the Resend HTTP API using net/http without extra dependencies.
type ResendClient struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

var _ Sender = (*ResendClient)(nil)

// NewResendClient constructs a ResendClient with default base URL and timeout.
func NewResendClient(apiKey string, opts ...ResendOption) *ResendClient {
	c := &ResendClient{
		APIKey:  strings.TrimSpace(apiKey),
		BaseURL: DefaultResendBaseURL,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

func (c *ResendClient) AddAudienceContact(ctx context.Context, audienceID, email, idempotencyKey string) (string, error) {
	payload := map[string]any{
		"email":        email,
		"unsubscribed": false,
	}
	var res struct {
		ID string `json:"id"`
	}
	endpoint := fmt.Sprintf("/audiences/%s/contacts", url.PathEscape(audienceID))
	if err := c.doJSONWithKey(ctx, http.MethodPost, endpoint, payload, &res, idempotencyKey); err != nil {
		return "", err
	}
	return res.ID, nil
}

func (c *ResendClient) SendEmail(ctx context.Context, req EmailRequest) (string, error) {
	payload := map[string]any{
		"from":    req.From,
		"to":      []string{req.To},
		"subject": req.Subject,
		"html":    req.HTML,
		"text":    req.Text,
	}
	if replyTo := strings.TrimSpace(req.ReplyTo); replyTo != "" {
		payload["reply_to"] = replyTo
	}
	var res struct {
		ID string `json:"id"`
	}
	if err := c.doJSONWithKey(ctx, http.MethodPost, "/emails", payload, &res, req.IdempotencyKey); err != nil {
		return "", err
	}
	return res.ID, nil
}

func (c *ResendClient) CreateBroadcast(ctx context.Context, req BroadcastRequest) (string, error) {
	payload := map[string]any{
		"audience_id": req.AudienceID,
		"from":        req.From,
		"subject":     req.Subject,
		"html":        req.HTML,
		"text":        req.Text,
		"name":        req.Name,
	}
	if replyTo := strings.TrimSpace(req.ReplyTo); replyTo != "" {
		payload["reply_to"] = replyTo
	}
	if scheduledAt := strings.TrimSpace(req.ScheduledAt); scheduledAt != "" {
		payload["scheduled_at"] = scheduledAt
	}
	var res struct {
		ID string `json:"id"`
	}
	if err := c.doJSONWithKey(ctx, http.MethodPost, "/broadcasts", payload, &res, req.IdempotencyKey); err != nil {
		return "", err
	}
	return res.ID, nil
}

func (c *ResendClient) GetBroadcast(ctx context.Context, broadcastID string) (BroadcastStatus, error) {
	endpoint := fmt.Sprintf("/broadcasts/%s", url.PathEscape(broadcastID))
	var status BroadcastStatus
	if err := c.doJSONWithKey(ctx, http.MethodGet, endpoint, nil, &status, ""); err != nil {
		return BroadcastStatus{}, err
	}
	return status, nil
}

func (c *ResendClient) SendBroadcast(ctx context.Context, broadcastID, idempotencyKey string) error {
	endpoint := fmt.Sprintf("/broadcasts/%s/send", url.PathEscape(broadcastID))
	return c.doJSONWithKey(ctx, http.MethodPost, endpoint, map[string]any{}, nil, idempotencyKey)
}

func (c *ResendClient) doJSON(ctx context.Context, method, path string, reqBody any, respBody any) error {
	return c.doJSONWithKey(ctx, method, path, reqBody, respBody, "")
}

func (c *ResendClient) doJSONWithKey(ctx context.Context, method, path string, reqBody any, respBody any, idempotencyKey string) error {
	if c == nil || c.APIKey == "" {
		return errors.New("resend: API key is not configured")
	}
	base := strings.TrimRight(c.BaseURL, "/")
	if base == "" {
		base = DefaultResendBaseURL
	}

	var bodyReader io.Reader
	if reqBody != nil {
		raw, err := json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("resend: marshal request: %w", err)
		}
		bodyReader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, base+path, bodyReader)
	if err != nil {
		return fmt.Errorf("resend: build request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if key := strings.TrimSpace(idempotencyKey); key != "" {
		req.Header.Set("Idempotency-Key", key)
	}

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("resend: request failed: %w", err)
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return fmt.Errorf("resend: read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errPayload struct {
			Message string `json:"message"`
			Name    string `json:"name"`
		}
		_ = json.Unmarshal(rawResp, &errPayload)
		msg := strings.TrimSpace(errPayload.Message)
		if msg == "" {
			msg = strings.TrimSpace(string(rawResp))
		}
		if msg == "" {
			msg = http.StatusText(resp.StatusCode)
		}
		return fmt.Errorf("resend: %s %s returned %d: %s", method, path, resp.StatusCode, msg)
	}

	if respBody != nil && len(bytes.TrimSpace(rawResp)) > 0 {
		if err := json.Unmarshal(rawResp, respBody); err != nil {
			return fmt.Errorf("resend: decode response: %w", err)
		}
	}
	return nil
}
