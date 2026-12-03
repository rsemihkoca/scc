package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata" // the user's zone must resolve in a minimal image

	"github.com/rsemihkoca/scc/scc-backend/internal/api"
	"github.com/rsemihkoca/scc/scc-backend/internal/campaign"
	"github.com/rsemihkoca/scc/scc-backend/internal/consent"
	"github.com/rsemihkoca/scc/scc-backend/internal/customerdata"
	"github.com/rsemihkoca/scc/scc-backend/internal/planner"
	"github.com/rsemihkoca/scc/scc-backend/internal/seed"
)

// version is set at build time: -ldflags "-X main.version=<git sha>".
var version = "dev"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// A cell serves exactly one brand (D03). The brand comes from the cell's config, never from a request.
	brand := os.Getenv("CELL_BRAND")
	if brand == "" {
		return errors.New("CELL_BRAND is required")
	}
	dataDir := envOr("DATA_DIR", "/data")
	logger = logger.With("brand", brand)

	consents, err := consent.Open(ctx, filepath.Join(dataDir, consent.FileName))
	if err != nil {
		return err
	}
	defer consents.Close()

	// The seed stands in for the data platform: it is the only writer of customer data.
	custPath := filepath.Join(dataDir, customerdata.FileName)
	custRW, err := customerdata.OpenRW(ctx, custPath)
	if err != nil {
		return err
	}
	start := time.Now()
	err = seed.Run(ctx, custRW, consents, brand, time.Now().UTC())
	custRW.Close()
	if err != nil {
		return err
	}
	logger.Info("data ready", "dir", dataDir, "seed_ms", time.Since(start).Milliseconds())

	customers, err := customerdata.OpenRO(custPath)
	if err != nil {
		return err
	}
	defer customers.Close()

	campaigns, err := campaign.Open(ctx, filepath.Join(dataDir, campaign.FileName))
	if err != nil {
		return err
	}
	defer campaigns.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", health)
	mux.HandleFunc("GET /api/overview", api.OverviewHandler(customers, consents, logger))
	vocab, err := api.LoadVocabulary(ctx, customers)
	if err != nil {
		return err
	}
	var pl planner.Planner = planner.Unconfigured{}
	if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
		pl = planner.NewClaude(key, envOr("LLM_MODEL", "claude-haiku-5-5"))
	} else {
		logger.Warn("ANTHROPIC_API_KEY not set: briefs are not read by an LLM")
	}
	composer := &api.Composer{Planner: pl, Customers: customers, Consents: consents, Store: campaigns,
		Vocab: vocab, Log: logger, Timeout: 60 * time.Second}
	api.Campaigns(mux, campaigns, composer, logger)

	addr := ":" + envOr("PORT", "8080")
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	errc := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", addr, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func health(w http.ResponseWriter, _ *http.Request) {
	api.WriteJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"version": version,
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
