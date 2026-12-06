// Package provider is the engine of the mock SMS provider and the mock email provider (two services,
// as in real life: sms/ and email/). It behaves like a real provider (errors, delays, 429 with
// Retry-After, responses lost after acceptance, malformed addresses rejected), so retry and
// rate-limit logic can be tested for real. Nobody is ever messaged. Each service brings its own API
// shape and address check (a Channel).
//
// Every fault is chosen deterministically from a hash of the idempotency key and how many times
// that key has been seen, so a run reproduces exactly. The same key is never delivered twice: a key
// already accepted returns its first result.
package provider

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"maps"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Config sets the fault rates (shares of first deliveries of a key, 0..1) and timings.
type Config struct {
	FailRate     float64       `json:"fail_rate"`     // 500
	ThrottleRate float64       `json:"throttle_rate"` // 429 with Retry-After, at random
	TimeoutRate  float64       `json:"timeout_rate"`  // accepted, but the answer comes after TimeoutDelay
	RateLimit    int           `json:"rate_limit"`    // deliveries per second per channel; above it: 429 (0: none)
	RetryAfter   time.Duration `json:"retry_after"`   // sent in Retry-After, whole seconds, at least 1
	MaxLatency   time.Duration `json:"max_latency"`   // each answer waits a seeded share of this
	TimeoutDelay time.Duration `json:"timeout_delay"`
	Seed         uint64        `json:"seed"`
}

// Default is a moderately unreliable provider.
var Default = Config{FailRate: 0.05, ThrottleRate: 0.03, TimeoutRate: 0.01, RateLimit: 100,
	RetryAfter: time.Second, MaxLatency: 50 * time.Millisecond, TimeoutDelay: 10 * time.Second, Seed: 1}

// Channel is what makes a provider an SMS or an email provider: its name, how it reads a request
// body (returning the recipient address), and which addresses it accepts.
type Channel struct {
	Name  string
	Read  func(body []byte) (to string, err error)
	Valid func(to string) bool
}

// Result is the answer to an accepted message.
type Result struct {
	ID        string `json:"id"`
	Duplicate bool   `json:"duplicate"` // the key was already accepted: nothing was delivered again
}

// Stats is what the provider saw. Tests assert on it: every key delivered at most once, the
// per-second peak of each channel within the limit.
type Stats struct {
	DeliveredPerKey map[string]int `json:"delivered_per_key"`
	MaxPerKey       int            `json:"max_per_key"`
	PeakPerSecond   map[string]int `json:"peak_per_second"`
	Totals          Totals         `json:"totals"`
}

type Totals struct {
	Requests   int `json:"requests"`
	Accepted   int `json:"accepted"`
	Duplicates int `json:"duplicates"`
	Throttled  int `json:"throttled"`
	Failed     int `json:"failed"`
	TimedOut   int `json:"timed_out"`
	Rejected   int `json:"rejected"`
}

// Provider is the mock. Serve it with Handler.
type Provider struct {
	channel   Channel
	mu        sync.Mutex
	cfg       Config
	clock     func() time.Time
	seen      map[string]int    // key -> requests so far
	accepted  map[string]Result // key -> first result
	perSecond map[string]map[int64]int
	stats     Stats
	next      int
}

func New(ch Channel, cfg Config, clock func() time.Time) *Provider {
	p := &Provider{channel: ch, clock: clock}
	p.reset(cfg)
	return p
}

func (p *Provider) reset(cfg Config) {
	p.cfg = cfg
	p.seen, p.accepted = map[string]int{}, map[string]Result{}
	p.perSecond = map[string]map[int64]int{p.channel.Name: {}}
	p.stats = Stats{DeliveredPerKey: map[string]int{}, PeakPerSecond: map[string]int{p.channel.Name: 0}}
	p.next = 0
}

// Handler serves POST /messages, GET /stats, POST /reset (a test control: a new config,
// everything forgotten) and GET /healthz.
func (p *Provider) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /messages", p.send)
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, p.Stats()) })
	mux.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		cfg := Default
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, problem(err.Error()))
			return
		}
		p.Reset(cfg)
		writeJSON(w, http.StatusOK, cfg)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return mux
}

// Reset forgets everything and takes a new config.
func (p *Provider) Reset(cfg Config) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.reset(cfg)
}

// outcome is what one request gets, decided before any waiting.
type outcome int

const (
	accept outcome = iota
	acceptThenHang
	fail
	throttle
	reject
	duplicate
)

func (p *Provider) send(w http.ResponseWriter, r *http.Request) {
	channel := p.channel.Name
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		writeJSON(w, http.StatusBadRequest, problem("Idempotency-Key is required"))
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	to, readErr := p.channel.Read(body)
	if err != nil || readErr != nil {
		writeJSON(w, http.StatusBadRequest, problem(fmt.Sprintf("bad %s request: %v", channel, errors.Join(err, readErr))))
		return
	}

	o, res, wait, retryAfter, hang := p.decide(channel, key, to)
	time.Sleep(wait)
	switch o {
	case accept, duplicate:
		writeJSON(w, http.StatusOK, res)
	case acceptThenHang: // delivered; the answer comes too late for the caller
		time.Sleep(hang)
		writeJSON(w, http.StatusOK, res)
	case fail:
		writeJSON(w, http.StatusInternalServerError, problem("provider error"))
	case throttle:
		w.Header().Set("Retry-After", fmt.Sprint(retryAfter))
		writeJSON(w, http.StatusTooManyRequests, problem("too many requests"))
	case reject:
		writeJSON(w, http.StatusBadRequest, problem("malformed address for "+channel))
	}
}

// decide picks the outcome under the lock, so every count is exact.
func (p *Provider) decide(channel, key, to string) (outcome, Result, time.Duration, int, time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stats.Totals.Requests++
	n := p.seen[key]
	p.seen[key] = n + 1
	u := p.unit(key, n, "outcome")
	wait := time.Duration(p.unit(key, n, "latency") * float64(p.cfg.MaxLatency))
	retryAfter := max(1, int(p.cfg.RetryAfter.Round(time.Second)/time.Second))

	if res, ok := p.accepted[key]; ok {
		p.stats.Totals.Duplicates++
		res.Duplicate = true
		return duplicate, res, wait, 0, 0
	}
	now := p.clock().Unix()
	switch {
	case u < p.cfg.FailRate:
		p.stats.Totals.Failed++
		return fail, Result{}, wait, 0, 0
	case u < p.cfg.FailRate+p.cfg.ThrottleRate, p.cfg.RateLimit > 0 && p.perSecond[channel][now] >= p.cfg.RateLimit:
		p.stats.Totals.Throttled++
		return throttle, Result{}, 0, retryAfter, 0
	case !p.channel.Valid(to):
		p.stats.Totals.Rejected++
		return reject, Result{}, wait, 0, 0
	}
	p.next++
	res := Result{ID: fmt.Sprintf("%s-%d", channel, p.next)}
	p.accepted[key] = res
	p.stats.DeliveredPerKey[key]++
	p.stats.MaxPerKey = max(p.stats.MaxPerKey, p.stats.DeliveredPerKey[key])
	p.stats.Totals.Accepted++
	p.perSecond[channel][now]++
	p.stats.PeakPerSecond[channel] = max(p.stats.PeakPerSecond[channel], p.perSecond[channel][now])
	if u < p.cfg.FailRate+p.cfg.ThrottleRate+p.cfg.TimeoutRate {
		p.stats.Totals.TimedOut++
		return acceptThenHang, res, wait, 0, p.cfg.TimeoutDelay
	}
	return accept, res, wait, 0, 0
}

// unit is a deterministic number in [0, 1) for (seed, key, attempt, purpose).
func (p *Provider) unit(key string, attempt int, purpose string) float64 {
	h := fnv.New64a()
	fmt.Fprintf(h, "%d|%s|%d|%s", p.cfg.Seed, key, attempt, purpose)
	return float64(h.Sum64()>>11) / float64(1<<53)
}

// Stats is a copy of what the provider saw so far.
func (p *Provider) Stats() Stats {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := p.stats
	s.DeliveredPerKey = maps.Clone(p.stats.DeliveredPerKey)
	s.PeakPerSecond = maps.Clone(p.stats.PeakPerSecond)
	return s
}

var phone = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// ValidPhone: an E.164 number.
func ValidPhone(to string) bool { return phone.MatchString(to) }

// ValidEmail: a plain parseable address whose domain has a dot.
func ValidEmail(to string) bool {
	a, err := mail.ParseAddress(to)
	if err != nil || a.Address != to {
		return false
	}
	_, domain, _ := strings.Cut(to, "@")
	return strings.Contains(domain, ".")
}

func problem(detail string) map[string]string { return map[string]string{"detail": detail} }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
