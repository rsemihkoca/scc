// Package api is the brief service's HTTP surface. Every endpoint is listed in this file.
package api

import (
	"log/slog"
	"net/http"

	"github.com/rsemihkoca/scc/scc-backend-brief/branddata"
	"github.com/rsemihkoca/scc/scc-backend-brief/brief"
)

// Deps is everything the handlers use. main builds it; tests build it with test stores.
type Deps struct {
	Briefs    *brief.Store
	BrandData *branddata.Reader
	Log       *slog.Logger
}

// NewHandler returns the service's HTTP handler.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health)
	mux.HandleFunc("GET /api/overview", overview(d))
	mux.HandleFunc("POST /api/briefs", createBrief(d))
	mux.HandleFunc("GET /api/briefs", listBriefs(d))
	mux.HandleFunc("GET /api/briefs/{id}", getBrief(d))
	return mux
}
