// The brief service: the marketer's briefs, their clarification and their audience.
// This file is the composition root: it reads config and wires every part by hand (no container).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // the user's zone must resolve in a minimal image

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/api"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/audience"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/crm"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planning"
)

type config struct {
	BriefDatabaseURL string // owner of the brief database
	CRMDatabaseURL   string // read-only role on the CRM database
	AnthropicAPIKey  string // empty: the AI is not configured and says so
	Model            string
	TimeZone         string // the user's zone (Ayşe: Europe/Istanbul)
	Port             string
}

func loadConfig() (config, error) {
	c := config{
		BriefDatabaseURL: os.Getenv("BRIEF_DATABASE_URL"),
		CRMDatabaseURL:   os.Getenv("CRM_DATABASE_URL"),
		AnthropicAPIKey:  os.Getenv("ANTHROPIC_API_KEY"),
		Model:            envOr("LLM_MODEL", "claude-haiku-5-5"),
		TimeZone:         envOr("USER_TIME_ZONE", "Europe/Istanbul"),
		Port:             envOr("PORT", "8080"),
	}
	if c.BriefDatabaseURL == "" || c.CRMDatabaseURL == "" {
		return c, errors.New("BRIEF_DATABASE_URL and CRM_DATABASE_URL are required")
	}
	return c, nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := loadConfig()
	if err != nil {
		return err
	}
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

	var ai planner.Planner = planner.Unconfigured{}
	if cfg.AnthropicAPIKey != "" {
		ai = planner.NewClaude(cfg.AnthropicAPIKey, cfg.Model)
	} else {
		log.Warn("ANTHROPIC_API_KEY is not set: briefs are not read by the AI")
	}

	briefs := brief.NewStore(briefDB)
	crmReader := crm.NewReader(crmDB)
	tenant, err := crmReader.Overview(ctx)
	if err != nil {
		return err
	}
	planningService := &planning.Service{
		Briefs:     briefs,
		Planner:    ai,
		Audience:   audience.Service{Counter: crmReader},
		Catalog:    crmReader,
		TenantName: tenant.Tenant.Name,
		Location:   loc,
		Clock:      time.Now,
		Log:        log,
	}

	handler := api.NewHandler(api.Deps{Briefs: briefs, Planning: planningService, CRM: crmReader, Log: log})
	srv := &http.Server{Addr: ":" + cfg.Port, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Info("listening", "port", cfg.Port, "model", cfg.Model)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
