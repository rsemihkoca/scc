// Package api is the brief service's HTTP surface (Huma: typed handlers, request validation and an
// OpenAPI document built from the types). Every endpoint is registered in this file.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"golang.org/x/time/rate"

	"scc/brief-service/brief"
	"scc/brief-service/campaign"
	"scc/brief-service/crm"
	"scc/brief-service/dossier"
	"scc/brief-service/observe"
	"scc/brief-service/planning"
	"scc/brief-service/sending"
)

// Deps is everything the handlers use. main builds it; tests build it with test doubles.
type Deps struct {
	Briefs    *brief.Store
	Planning  *planning.Service
	Campaigns *campaign.Service
	Dossier   dossier.Builder
	Sending   *sending.Sender
	CRM       *crm.Reader
	Ready     func(context.Context) error // nil error: the service can serve requests
	Log       *slog.Logger
	// Spend bounds bursts of requests that call the AI (create, answer, replan): every one costs
	// money and there is no login yet. The daily/monthly budget is planning's (D25). Unset: no limit.
	Spend *rate.Limiter
}

func init() { huma.DefaultArrayNullable = false } // a list is never null (owner's rule)

// NewHandler returns the service's HTTP handler. The OpenAPI document is at /openapi.json and the
// reference page at /docs.
func NewHandler(d Deps) http.Handler {
	mux := http.NewServeMux()
	cfg := huma.DefaultConfig("Smart Campaign Composer — brief service", "1.0.0")
	cfg.Info.Description = "Briefs, their clarification and their audience. One tenant per service (D03)."
	cfg.CreateHooks = nil // no "$schema" link in every response body
	api := humago.New(mux, cfg)
	h := handlers{d}
	api.UseMiddleware(briefOf(d))
	ai := huma.Middlewares{spendLimit(api, d.Spend)} // only on the operations that call the AI

	huma.Get(api, "/healthz", h.health, op("health", "Liveness: the process answers"))
	huma.Get(api, "/readyz", h.readiness, op("readiness", "Readiness: both databases answer"))
	huma.Get(api, "/api/overview", h.overview, op("overview", "The tenant's CRM at a glance"))
	huma.Get(api, "/api/briefs", h.listBriefs, op("list-briefs", "Briefs not deleted, newest first, each with its folder"))
	huma.Register(api, huma.Operation{OperationID: "create-brief", Method: http.MethodPost, Path: "/api/briefs",
		Summary: "Store a brief and plan it", DefaultStatus: http.StatusCreated, Middlewares: ai}, h.createBrief)
	huma.Get(api, "/api/briefs/{id}", h.getBrief, op("get-brief", "A brief, its versions and its latest plan"))
	huma.Get(api, "/api/b/{uid}", h.getBriefByUID, op("get-brief-by-uid", "A brief by its public id (UUID), as the UI links it"))
	huma.Post(api, "/api/briefs/{id}/answers", h.answerBrief, op("answer-brief", "Answer the open questions: a new version, planned again", ai))
	huma.Post(api, "/api/briefs/{id}/replan", h.replanBrief, op("replan-brief", "Retry a failed planning attempt", ai))
	registerCampaign(api, h, ai)
	huma.Get(api, "/api/briefs/{id}/dossier", h.dossier, op("brief-dossier", "Everything about a brief, end to end, with trace links (for people and for AI debugging)"))
	mux.Handle("GET /metrics", observe.Metrics()) // Prometheus
	registerSending(api, h)
	registerLibrary(api, h)
	huma.Post(api, "/api/briefs/{id}/undo", h.undoAnswer, op("undo-answer", "Take back an answer the AI rejected (no AI call)"))
	// A page on another site cannot make the marketer's browser call the API (start a send, spend
	// the AI budget): unsafe requests whose Sec-Fetch-Site / Origin is not this site are refused.
	// Requests without those headers (curl, tests, other services) are not from a browser and pass.
	return observe.Requests(d.Log, http.NewCrossOriginProtection().Handler(mux))
}

// spendLimit answers 429 beyond the limiter's rate. A nil limiter: no limit (tests).
func spendLimit(api huma.API, l *rate.Limiter) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if l != nil && !l.Allow() {
			ctx.SetHeader("Retry-After", "10")
			huma.WriteErr(api, ctx, http.StatusTooManyRequests, "Too many AI requests right now; wait a few seconds and try again.")
			return
		}
		next(ctx)
	}
}

func op(id, summary string, mw ...huma.Middlewares) func(*huma.Operation) {
	return func(o *huma.Operation) {
		o.OperationID, o.Summary = id, summary
		for _, m := range mw {
			o.Middlewares = append(o.Middlewares, m...)
		}
	}
}

// briefOf marks every request about a brief, or about its campaign, with the brief's id: its log
// line, its spans and everything it starts carry brief_id, so one id follows the whole story.
func briefOf(d Deps) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		path := ctx.Operation().Path
		if uid := ctx.Param("uid"); uid != "" {
			next(huma.WithContext(ctx, observe.WithBrief(ctx.Context(), uid)))
			return
		}
		id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
		switch {
		case err != nil:
		case strings.HasPrefix(path, "/api/briefs/{id}") && d.Briefs != nil:
			if uid, err := d.Briefs.UIDOf(ctx.Context(), id); err == nil {
				ctx = huma.WithContext(ctx, observe.WithBrief(ctx.Context(), uid))
			}
		case strings.HasPrefix(path, "/api/campaigns/{id}") && d.Campaigns != nil:
			if uid, err := d.Campaigns.Store.BriefOf(ctx.Context(), id); err == nil {
				ctx = huma.WithContext(ctx, observe.WithBrief(ctx.Context(), uid))
			}
		}
		next(ctx)
	}
}
