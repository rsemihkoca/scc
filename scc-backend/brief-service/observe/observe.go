// Package observe is the service's metrics and request logs, in one place. Metrics are Prometheus
// (GET /metrics): the four golden signals for HTTP (traffic, errors, latency; saturation is the
// sending queue) and the domain's own: planning attempts, AI calls, deliveries, provider calls.
// Every request gets an id (X-Request-ID, taken from the caller or made here) that is in its log
// line and its response, so one request can be followed end to end.
package observe

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/trace"
)

var (
	requests = promauto.NewCounterVec(prometheus.CounterOpts{Name: "scc_http_requests_total",
		Help: "HTTP requests by route, method and status."}, []string{"route", "method", "status"})
	latency = promauto.NewHistogramVec(prometheus.HistogramOpts{Name: "scc_http_request_seconds",
		Help: "HTTP request latency by route.", Buckets: prometheus.DefBuckets}, []string{"route"})

	PlanAttempts = promauto.NewCounterVec(prometheus.CounterOpts{Name: "scc_plan_attempts_total",
		Help: "Planning attempts by outcome (ready, clarify, reject, error)."}, []string{"outcome"})
	PlanSeconds = promauto.NewHistogram(prometheus.HistogramOpts{Name: "scc_plan_seconds",
		Help: "How long a planning attempt takes.", Buckets: []float64{1, 2, 5, 10, 20, 40, 80}})

	AICalls = promauto.NewCounterVec(prometheus.CounterOpts{Name: "scc_ai_calls_total",
		Help: "Model calls by kind (read, rule, message) and result (ok, unusable, unavailable)."}, []string{"call", "result"})
	AISeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{Name: "scc_ai_call_seconds",
		Help: "Model call latency by kind.", Buckets: []float64{0.5, 1, 2, 4, 8, 16, 32}}, []string{"call"})

	Deliveries = promauto.NewCounterVec(prometheus.CounterOpts{Name: "scc_deliveries_total",
		Help: "Deliveries that reached a final status, by channel and status."}, []string{"channel", "status"})
	ProviderCalls = promauto.NewHistogramVec(prometheus.HistogramOpts{Name: "scc_provider_call_seconds",
		Help: "Provider call latency by channel and outcome.", Buckets: prometheus.DefBuckets}, []string{"channel", "outcome"})
)

// Gauge registers a value read when metrics are scraped (e.g. pending deliveries: the queue's
// saturation).
func Gauge(name, help string, read func() float64) {
	promauto.NewGaugeFunc(prometheus.GaugeOpts{Name: name, Help: help}, read)
}

// Metrics serves GET /metrics.
func Metrics() http.Handler { return promhttp.Handler() }

// Requests traces, logs and measures every request. The route is the matched pattern
// ("POST /api/briefs/{id}/answers"), so ids do not explode the metric's labels. The acting user
// comes from X-User until there is a login ("anonymous" otherwise).
func Requests(log *slog.Logger, next http.Handler) http.Handler {
	return otelhttp.NewHandler(logged(log, next), "http")
}

func logged(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := r.Header.Get("X-User")
		if user == "" {
			user = "anonymous"
		}
		r = r.WithContext(context.WithValue(WithUser(r.Context(), user), briefHolderKey{}, &briefHolder{}))
		start := time.Now()
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			b := make([]byte, 8)
			rand.Read(b)
			id = hex.EncodeToString(b)
		}
		w.Header().Set("X-Request-ID", id)
		rec := &status{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)
		route := r.Pattern
		if route == "" {
			route = "unmatched"
		}
		trace.SpanFromContext(r.Context()).SetName(route)
		took := time.Since(start)
		requests.WithLabelValues(route, r.Method, strconv.Itoa(rec.code)).Inc()
		latency.WithLabelValues(route).Observe(took.Seconds())
		level := slog.LevelInfo
		if rec.code >= 500 {
			level = slog.LevelError
		}
		log.Log(r.Context(), level, "request", "id", id, "method", r.Method, "route", route, "path", r.URL.Path,
			"status", rec.code, "ms", took.Milliseconds())
	})
}

type status struct {
	http.ResponseWriter
	code int
}

func (s *status) WriteHeader(code int) { s.code = code; s.ResponseWriter.WriteHeader(code) }

// Flush keeps streaming responses (SSE) streaming through the wrapper.
func (s *status) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap lets http.ResponseController reach the real writer.
func (s *status) Unwrap() http.ResponseWriter { return s.ResponseWriter }
