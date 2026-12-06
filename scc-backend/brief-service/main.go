// The brief service: the marketer's briefs, their clarification and their audience.
// This file is the composition root: it reads config and wires every part by hand (no container).
package main

import (
	"context"
	"errors"
	pg "github.com/go-jet/jet/v2/postgres"
	"golang.org/x/time/rate"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"scc/brief-service/briefdb"
	t "scc/brief-service/briefdb/table"
	"scc/brief-service/dossier"
	"scc/brief-service/observe"
	"syscall"
	"time"
	_ "time/tzdata" // the user's zone must resolve in a minimal image

	"github.com/jackc/pgx/v5/pgxpool"

	"scc/brief-service/api"
	"scc/brief-service/audience"
	"scc/brief-service/brief"
	"scc/brief-service/budget"
	"scc/brief-service/campaign"
	"scc/brief-service/config"
	"scc/brief-service/crm"
	"scc/brief-service/planner"
	"scc/brief-service/planning"
	"scc/brief-service/sending"
)

func main() {
	// `brief-service healthcheck`: asks the running service whether it is ready (Compose's
	// healthcheck in the distroless image, which has no shell, wget or curl).
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	tel, err := observe.Setup(ctx, cfg.TraceEndpoint, "brief-service")
	if err != nil {
		return err
	}
	defer tel.Shutdown(context.WithoutCancel(ctx))
	// Every line to stdout (JSON) and to the log store, each with trace_id, span_id and user.
	log := slog.New(observe.LogHandler{Handler: slog.NewMultiHandler(slog.NewJSONHandler(os.Stdout, nil), tel.Logs)})
	slog.SetDefault(log)
	loc, err := time.LoadLocation(cfg.TimeZone)
	if err != nil {
		return err
	}

	briefDB, err := pgxpool.New(ctx, cfg.BriefDatabaseURL)
	if err != nil {
		return err
	}
	defer briefDB.Close()
	crmDB, err := pgxpool.New(ctx, cfg.CRMDatabaseURL)
	if err != nil {
		return err
	}
	defer crmDB.Close()
	senderDB, err := pgxpool.New(ctx, cfg.CRMSenderURL)
	if err != nil {
		return err
	}
	defer senderDB.Close()

	// With a key: the model, every answer recorded (D18). Without: the recorded answers replayed.
	var ai planner.Model = planner.Unconfigured{}
	replaying := false // replayed answers cost nothing: no AI budget
	switch {
	case cfg.AnthropicAPIKey != "":
		ai = planner.NewClaude(cfg.AnthropicAPIKey, cfg.Model)
		if cfg.RecordingsDir != "" {
			ai = &planner.Recording{Inner: ai, Dir: cfg.RecordingsDir}
			if cfg.FillRecordings { // the owner's tool: recorded answers replay, only missing ones are asked
				replay, err := planner.LoadReplay(cfg.RecordingsDir)
				if err != nil {
					return err
				}
				ai = planner.ReplayFirst{Replay: replay, Live: ai}
				log.Warn("AI_FILL_RECORDINGS: recorded answers replay; only new calls reach the model")
			}
		}
	case cfg.RecordingsDir != "":
		replay, err := planner.LoadReplay(cfg.RecordingsDir)
		if err != nil {
			return err
		}
		ai = replay
		replaying = true
		log.Warn("ANTHROPIC_API_KEY is not set: replaying recorded AI answers", "answers", replay.Len())
	default:
		log.Warn("ANTHROPIC_API_KEY is not set: briefs are not read by the AI")
	}

	ai = planner.Measured{Inner: ai} // every model call counted and timed (/metrics)
	briefs := brief.NewStore(briefDB)
	crmReader := crm.NewReader(crmDB)
	tenant, err := crmReader.Overview(ctx)
	if err != nil {
		return err
	}
	planningService := &planning.Service{
		Briefs:     briefs,
		Planner:    planner.Planner{Model: ai},
		Audience:   audience.Service{Counter: crmReader},
		Catalog:    crmReader,
		TenantName: tenant.Tenant.Name,
		Location:   loc,
		Clock:      time.Now,
		Log:        log,
		Background: true, // the UI follows each attempt's progress
	}
	campaigns := &campaign.Service{
		Store:      campaign.NewStore(briefDB),
		Briefs:     briefs,
		Audience:   audience.Service{Counter: crmReader},
		CRM:        crmReader,
		Names:      crm.NewNames(senderDB),
		Planner:    planner.Planner{Model: ai},
		TenantName: tenant.Tenant.Name,
		Location:   loc,
		Clock:      time.Now,
		Log:        log,
	}
	if !replaying { // one AI budget for planning and messages (D25)
		b := budget.New(briefDB, cfg.AIDailyLimit, cfg.AIMonthlyLimit, loc)
		spend := func(ctx context.Context) error { return b.Spend(ctx, time.Now()) }
		planningService.Budget, campaigns.Budget = spend, spend
	}

	if err := planningService.RecoverInterrupted(ctx); err != nil {
		return err
	}

	// Sending (D27): River's tables are migrated by the owner role; the sender works as the app role.
	if err := migrateRiver(ctx, cfg.BriefOwnerURL); err != nil {
		return err
	}
	sendCfg := sending.Default
	sendCfg.SMSProviderURL, sendCfg.EmailProviderURL, sendCfg.RatePerSecond = cfg.SMSProviderURL, cfg.EmailProviderURL, min(cfg.SendRate, 100) // the case: at most 100 a second per channel
	sender, err := sending.New(briefDB, crm.NewContacts(senderDB), sendCfg, time.Now, log)
	observe.Gauge("scc_deliveries_pending", "Deliveries waiting to be sent (the sending queue's saturation).", func() float64 {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		var n int64
		d := t.Deliveries
		briefdb.Scan(ctx, briefDB, pg.SELECT(pg.COUNT(pg.STAR)).FROM(d).WHERE(d.Status.EQ(pg.String(string(sending.Pending)))), &n)
		return float64(n)
	})
	if err != nil {
		return err
	}
	// River gets a context that a signal does not cancel: cancelling it would cancel the sends in
	// flight. On a signal the sender stops softly below (running sends finish, nothing new starts).
	if err := sender.Start(context.WithoutCancel(ctx)); err != nil {
		return err
	}
	defer func() { // soft stop within the shutdown timeout, then cancel what is still running
		soft, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := sender.Stop(soft); err != nil {
			log.Warn("sends still running at shutdown: cancelled (retried by the next start)", "err", err)
			sender.Kill(context.Background())
		}
	}()
	// Approval only freezes the message and the recipients; the send starts from the sending page
	// (POST /api/campaigns/{id}/start), when the marketer says so.

	handler := api.NewHandler(api.Deps{Briefs: briefs, Planning: planningService, Campaigns: campaigns, Sending: sender, CRM: crmReader,
		Dossier: dossier.Builder{Briefs: briefs, Campaigns: campaigns, Sending: sender, TraceBase: cfg.TraceUI},
		Ready:   ready(briefDB, crmDB, senderDB), Log: log,
		Spend: rate.NewLimiter(rate.Every(3*time.Second), 10)}) // ~20 AI requests a minute, bursts of 10
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Info("listening", "port", cfg.Port, "model", cfg.Model)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-closed // the requests in flight are answered before the sender stops
	return nil
}

// migrateRiver creates or updates River's queue tables, as the database owner.
func migrateRiver(ctx context.Context, ownerURL string) error {
	owner, err := pgxpool.New(ctx, ownerURL)
	if err != nil {
		return err
	}
	defer owner.Close()
	return sending.Migrate(ctx, owner)
}

// ready reports whether both databases answer (the /readyz probe).
func ready(dbs ...*pgxpool.Pool) func(context.Context) error {
	return func(ctx context.Context) error {
		for _, db := range dbs {
			if err := db.Ping(ctx); err != nil {
				return err
			}
		}
		return nil
	}
}

func healthcheck() int {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	c := http.Client{Timeout: 2 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + port + "/readyz")
	if err != nil {
		return 1
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
