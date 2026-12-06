package sending

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// Outgoing is one rendered message for one address. Subject is used by email only.
type Outgoing struct {
	To      string
	Subject string
	Text    string
}

// Outcome is what the provider answered: exactly one of the four.
type Outcome interface{ isOutcome() }

type (
	Accepted  struct{ ID string }                // delivered (or already delivered under this key)
	Throttled struct{ RetryAfter time.Duration } // 429: try again after RetryAfter
	Rejected  struct{ Detail string }            // 4xx: it will never be accepted
	// 5xx, timeout, connection: try again later. Lost: the call may have reached the provider (no
	// answer came back: a timeout or a broken connection); a 5xx answer means it was not taken.
	Unreachable struct {
		Err  error
		Lost bool
	}
)

func (Accepted) isOutcome()    {}
func (Throttled) isOutcome()   {}
func (Rejected) isOutcome()    {}
func (Unreachable) isOutcome() {}

// Providers are the SMS provider and the email provider: two services with their own APIs, as in
// real life (the mocks: scc-backend/mock-providers).
type Providers struct {
	SMS, Email string       // base URLs
	HTTP       *http.Client // its Timeout bounds every call
}

// Send posts one message to the channel's provider, in that provider's shape. key is the
// idempotency key (IdempotencyKey: service, campaign, delivery), so a retry after a lost answer is recognised by the provider
// and never delivered twice (D27).
func (p Providers) Send(ctx context.Context, channel, key string, m Outgoing) Outcome {
	url, payload := p.SMS, any(struct {
		To   string `json:"to"`
		Text string `json:"text"`
	}{m.To, m.Text})
	if channel == "email" {
		url, payload = p.Email, struct {
			To      string `json:"to"`
			Subject string `json:"subject"`
			Body    string `json:"body"`
		}{m.To, m.Subject, m.Text}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Unreachable{Err: err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url+"/messages", bytes.NewReader(body))
	if err != nil {
		return Unreachable{Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	res, err := p.HTTP.Do(req)
	if err != nil {
		return Unreachable{Err: err, Lost: true} // sent, maybe taken: no answer came back
	}
	defer res.Body.Close()
	var answer struct {
		ID     string `json:"id"`
		Detail string `json:"detail"`
	}
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<16))
	_ = json.Unmarshal(raw, &answer)
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300 && answer.ID != "":
		return Accepted{answer.ID}
	case res.StatusCode == http.StatusTooManyRequests:
		return Throttled{retryAfter(res.Header.Get("Retry-After"))}
	case res.StatusCode >= 400 && res.StatusCode < 500:
		return Rejected{fmt.Sprintf("%d %s", res.StatusCode, answer.Detail)}
	}
	return Unreachable{Err: fmt.Errorf("provider answered %d", res.StatusCode)} // it answered: not taken
}

// retryAfter reads Retry-After in seconds; a missing or odd value means one second.
func retryAfter(h string) time.Duration {
	if n, err := strconv.Atoi(h); err == nil && n > 0 {
		return time.Duration(n) * time.Second
	}
	return time.Second
}
