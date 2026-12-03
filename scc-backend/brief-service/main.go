// The brief service: the marketer's briefs and, later, sending them to the AI.
// It owns the brief database and reads the CRM database (read-only role).
// This file only reads config and wires the parts together.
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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/api"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/crm"
)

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

	briefURL := os.Getenv("BRIEF_DATABASE_URL") // owner of the brief database
	crmURL := os.Getenv("CRM_DATABASE_URL")     // read-only role on the CRM database
	if briefURL == "" || crmURL == "" {
		return errors.New("BRIEF_DATABASE_URL and CRM_DATABASE_URL are required")
	}
	port := envOr("PORT", "8080")

	briefDB, err := pgxpool.New(ctx, briefURL)
	if err != nil {
		return err
	}
	defer briefDB.Close()

	crmDB, err := pgxpool.New(ctx, crmURL)
	if err != nil {
		return err
	}
	defer crmDB.Close()

	handler := api.NewHandler(api.Deps{
		Briefs: brief.NewStore(briefDB),
		CRM:    crm.NewReader(crmDB),
		Log:    log,
	})
	srv := &http.Server{Addr: ":" + port, Handler: handler, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Info("listening", "port", port)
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
