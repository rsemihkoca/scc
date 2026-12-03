// The campaign service of one brand (D03: one service per brand, its own data).
// This file only reads config and wires the parts together.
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

	"github.com/rsemihkoca/scc/services/campaign/consents"
	"github.com/rsemihkoca/scc/services/campaign/customers"
	"github.com/rsemihkoca/scc/services/campaign/overview"
	"github.com/rsemihkoca/scc/services/campaign/seed"
)

type config struct {
	Brand   string // which brand this service serves; never taken from a request
	DataDir string
	Port    string
}

func loadConfig() (config, error) {
	c := config{
		Brand:   os.Getenv("BRAND"),
		DataDir: envOr("DATA_DIR", "/data"),
		Port:    envOr("PORT", "8080"),
	}
	if c.Brand == "" {
		return c, errors.New("BRAND is required")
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
	log = log.With("brand", cfg.Brand)

	// 1. Stores.
	cons, err := consents.Open(ctx, filepath.Join(cfg.DataDir, consents.FileName))
	if err != nil {
		return err
	}
	defer cons.Close()

	custPath := filepath.Join(cfg.DataDir, customers.FileName)
	if err := seedOnce(ctx, custPath, cons, cfg.Brand, log); err != nil {
		return err
	}
	cust, err := customers.Open(custPath)
	if err != nil {
		return err
	}
	defer cust.Close()

	// 2. HTTP.
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	mux.HandleFunc("GET /api/overview", overview.Handler(cust, cons, log))

	srv := &http.Server{Addr: ":" + cfg.Port, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Info("listening", "port", cfg.Port)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// seedOnce fills the customer data on first boot. The seed stands in for the data platform.
func seedOnce(ctx context.Context, path string, cons *consents.Store, brand string, log *slog.Logger) error {
	db, err := customers.OpenForSeed(ctx, path)
	if err != nil {
		return err
	}
	defer db.Close()
	start := time.Now()
	if err := seed.Run(ctx, db, cons.DB(), brand, time.Now()); err != nil {
		return err
	}
	log.Info("data ready", "ms", time.Since(start).Milliseconds())
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
