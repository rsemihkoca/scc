// Package api is the brief service's HTTP surface. Every endpoint is listed in this file.
package api

import (
	"context"
	"log/slog"
	"net/http"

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
}

// NewHandler returns the service's HTTP handler.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health)      // liveness: the process answers
	mux.HandleFunc("GET /readyz", readiness(d)) // readiness: its databases answer
	mux.HandleFunc("GET /api/health", health)
	mux.HandleFunc("GET /api/overview", overview(d))
	mux.HandleFunc("GET /api/briefs", listBriefs(d))
	mux.HandleFunc("POST /api/briefs", createBrief(d))              // new brief, then plan it
	mux.HandleFunc("GET /api/briefs/{id}", getBrief(d))             // brief, versions, latest plan
	mux.HandleFunc("POST /api/briefs/{id}/answers", answerBrief(d)) // answers -> new version -> plan
	mux.HandleFunc("POST /api/briefs/{id}/replan", replanBrief(d))  // plan the latest version again
	return mux
}
