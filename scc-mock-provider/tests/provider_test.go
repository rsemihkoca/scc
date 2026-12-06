package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/scc-mock-provider/provider"
)

// The mock must behave like a provider the sender cannot trust, but never deliver twice.

func server(t *testing.T, cfg provider.Config, clock func() time.Time) (*httptest.Server, *provider.Provider) {
	t.Helper()
	p := provider.New(cfg, clock)
	s := httptest.NewServer(p.Handler())
	t.Cleanup(s.Close)
	return s, p
}

func post(t *testing.T, s *httptest.Server, channel, key, to string) (int, provider.Result, string) {
	t.Helper()
	body, _ := json.Marshal(provider.Request{To: to, Text: "Merhaba"})
	req, _ := http.NewRequest(http.MethodPost, s.URL+"/"+channel+"/messages", bytes.NewReader(body))
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var r provider.Result
	json.NewDecoder(res.Body).Decode(&r)
	return res.StatusCode, r, res.Header.Get("Retry-After")
}

var clean = provider.Config{RateLimit: 0, Seed: 1}

func TestTheSameKeyIsDeliveredOnce(t *testing.T) {
	s, p := server(t, clean, time.Now)
	code, first, _ := post(t, s, "sms", "k1", "+905301234567")
	if code != 200 || first.Duplicate {
		t.Fatalf("first: %d %+v", code, first)
	}
	code, again, _ := post(t, s, "sms", "k1", "+905301234567")
	if code != 200 || !again.Duplicate || again.ID != first.ID {
		t.Fatalf("again: %d %+v, want the first result as a duplicate", code, again)
	}
	st := p.Stats()
	if st.MaxPerKey != 1 || st.Totals.Accepted != 1 || st.Totals.Duplicates != 1 {
		t.Fatalf("stats %+v", st)
	}
}

func TestFaultsAreDeterministicPerKeyAndAttempt(t *testing.T) {
	cfg := provider.Config{FailRate: 0.3, ThrottleRate: 0.2, RetryAfter: time.Second, Seed: 7}
	run := func() []int {
		s, _ := server(t, cfg, time.Now)
		var codes []int
		for i := range 40 {
			for range 3 { // three attempts per key: a fault on one attempt is not a fault forever
				code, _, _ := post(t, s, "sms", fmt.Sprintf("key-%d", i), "+905301234567")
				codes = append(codes, code)
			}
		}
		return codes
	}
	a, b := run(), run()
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Fatal("two runs with the same seed differ")
	}
	seen := map[int]bool{}
	for _, c := range a {
		seen[c] = true
	}
	if !seen[200] || !seen[500] || !seen[429] {
		t.Fatalf("expected 200, 500 and 429 among %v", seen)
	}
}

func TestThrottleSaysWhenToRetry(t *testing.T) {
	s, _ := server(t, provider.Config{ThrottleRate: 1, RetryAfter: 2 * time.Second, Seed: 1}, time.Now)
	code, _, retryAfter := post(t, s, "email", "k", "a@example.com")
	if code != 429 || retryAfter != "2" {
		t.Fatalf("%d Retry-After=%q", code, retryAfter)
	}
}

func TestAboveTheRateLimitIsThrottled(t *testing.T) {
	frozen := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC) // every request in the same second
	s, p := server(t, provider.Config{RateLimit: 5, Seed: 1}, func() time.Time { return frozen })
	throttled := 0
	for i := range 8 {
		if code, _, _ := post(t, s, "sms", fmt.Sprint(i), "+905301234567"); code == 429 {
			throttled++
		}
	}
	if throttled != 3 || p.Stats().PeakPerSecond["sms"] != 5 {
		t.Fatalf("throttled %d, peak %d", throttled, p.Stats().PeakPerSecond["sms"])
	}
}

func TestMalformedAddressesAreRejected(t *testing.T) {
	s, _ := server(t, clean, time.Now)
	for _, c := range []struct{ channel, to string }{
		{"sms", "05301234567"}, {"sms", "+90 530"}, {"email", "not-an-address"}, {"email", "x@localhost"},
	} {
		if code, _, _ := post(t, s, c.channel, "k-"+c.to, c.to); code != 400 {
			t.Errorf("%s %q: %d, want 400", c.channel, c.to, code)
		}
	}
	if code, _, _ := post(t, s, "sms", "", "+905301234567"); code != 400 {
		t.Errorf("no Idempotency-Key: %d, want 400", code)
	}
}

func TestAcceptedButTheAnswerComesTooLate(t *testing.T) {
	s, p := server(t, provider.Config{TimeoutRate: 1, TimeoutDelay: 300 * time.Millisecond, Seed: 1}, time.Now)
	client := http.Client{Timeout: 50 * time.Millisecond}
	body, _ := json.Marshal(provider.Request{To: "+905301234567", Text: "x"})
	req, _ := http.NewRequest(http.MethodPost, s.URL+"/sms/messages", bytes.NewReader(body))
	req.Header.Set("Idempotency-Key", "late")
	if _, err := client.Do(req); err == nil {
		t.Fatal("the answer should have timed out")
	}
	if p.Stats().DeliveredPerKey["late"] != 1 {
		t.Fatal("it was delivered even though the caller did not hear back")
	}
	code, r, _ := post(t, s, "sms", "late", "+905301234567")
	if code != 200 || !r.Duplicate || p.Stats().MaxPerKey != 1 {
		t.Fatalf("the retry must get the first result, not a second delivery: %d %+v", code, r)
	}
}
