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

// Outgoing is one rendered message for one address.
type Outgoing struct {
	To      string `json:"to"`
	Subject string `json:"subject"` // email only
	Text    string `json:"text"`
}

// Outcome is what the provider answered: exactly one of the four.
type Outcome interface{ isOutcome() }

type (
	Accepted    struct{ ID string }                // delivered (or already delivered under this key)
	Throttled   struct{ RetryAfter time.Duration } // 429: try again after RetryAfter
	Rejected    struct{ Detail string }            // 4xx: it will never be accepted
	Unreachable struct{ Err error }                // 5xx, timeout, connection: try again later
)

func (Accepted) isOutcome()    {}
func (Throttled) isOutcome()   {}
func (Rejected) isOutcome()    {}
func (Unreachable) isOutcome() {}

// Provider is the SMS/email provider's HTTP API (the mock in this case: scc-mock-provider).
type Provider struct {
	BaseURL string
	HTTP    *http.Client // its Timeout bounds every call
}

// Send posts one message. key is the idempotency key: the delivery's id, so a retry after a lost
// answer is recognised by the provider and never delivered twice (D27).
func (p Provider) Send(ctx context.Context, channel, key string, m Outgoing) Outcome {
	body, err := json.Marshal(m)
	if err != nil {
		return Unreachable{err}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+"/"+channel+"/messages", bytes.NewReader(body))
	if err != nil {
		return Unreachable{err}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	res, err := p.HTTP.Do(req)
	if err != nil {
		return Unreachable{err}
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
	return Unreachable{fmt.Errorf("provider answered %d", res.StatusCode)}
}

// retryAfter reads Retry-After in seconds; a missing or odd value means one second.
func retryAfter(h string) time.Duration {
	if n, err := strconv.Atoi(h); err == nil && n > 0 {
		return time.Duration(n) * time.Second
	}
	return time.Second
}
