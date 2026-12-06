// Package api is the brief service's HTTP surface (Huma: typed handlers, request validation and an
// OpenAPI document built from the types). Every endpoint is registered in this file.
package api

import (
	"context"
	"golang.org/x/time/rate"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/crm"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planning"
)

// Deps is everything the handlers use. main builds it; tests build it with test doubles.
type Deps struct {
	Briefs   *brief.Store
	Planning *planning.Service
	CRM      *crm.Reader
	Ready    func(context.Context) error // nil error: the service can serve requests
	Log      *slog.Logger
	// Spend bounds the requests that call the AI (create, answer, replan): every one costs money
	// and there is no login yet. Unset: no limit (tests).
	Spend *rate.Limiter
}

func init() { huma.DefaultArrayNullable = false } // a list is never null (owner's rule)

// NewHandler returns the service's HTTP handler. The OpenAPI document is at /openapi.json and the
// reference page at /docs.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health)      // liveness: the process answers
	mux.HandleFunc("GET /readyz", readiness(d)) // readiness: its databases answer

	cfg := huma.DefaultConfig("Smart Campaign Composer — brief service", "1.0.0")
	cfg.Info.Description = "Briefs, their clarification and their audience. One tenant per service (D03)."
	cfg.CreateHooks = nil // no "$schema" link in every response body
	api := humago.New(mux, cfg)
	h := handlers{d}

	huma.Get(api, "/api/overview", h.overview, op("overview", "The tenant's CRM at a glance"))
	huma.Get(api, "/api/briefs", h.listBriefs, op("list-briefs", "Briefs, newest first"))
	huma.Register(api, huma.Operation{OperationID: "create-brief", Method: http.MethodPost, Path: "/api/briefs",
		Summary: "Store a brief and plan it", DefaultStatus: http.StatusCreated}, h.createBrief)
	huma.Get(api, "/api/briefs/{id}", h.getBrief, op("get-brief", "A brief, its versions and its latest plan"))
	huma.Post(api, "/api/briefs/{id}/answers", h.answerBrief, op("answer-brief", "Answer the open questions: a new version, planned again"))
	huma.Post(api, "/api/briefs/{id}/replan", h.replanBrief, op("replan-brief", "Plan the latest version again"))
	huma.Post(api, "/api/briefs/{id}/undo", h.undoAnswer, op("undo-answer", "Take back an answer the AI rejected"))
	return limitSpend(d.Spend, mux)
}

// limitSpend answers 429 to AI-calling requests (every POST) beyond the limiter's rate.
func limitSpend(l *rate.Limiter, next http.Handler) http.Handler {
	if l == nil {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && !l.Allow() {
			w.Header().Set("Retry-After", "10")
			writeJSON(w, http.StatusTooManyRequests, map[string]any{"title": "Too Many Requests", "status": 429,
				"detail": "Too many AI requests right now; wait a few seconds and try again."})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func op(id, summary string) func(*huma.Operation) {
	return func(o *huma.Operation) { o.OperationID, o.Summary = id, summary }
}
