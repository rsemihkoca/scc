// The brief service: the marketer's briefs and, later, sending them to the AI.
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

	"github.com/rsemihkoca/scc/scc-backend-brief/api"
	"github.com/rsemihkoca/scc/scc-backend-brief/branddata"
	"github.com/rsemihkoca/scc/scc-backend-brief/brief"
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

	databaseURL := os.Getenv("DATABASE_URL") // as the "brief" role
	if databaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	port := envOr("PORT", "8080")

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	briefs, err := brief.NewStore(ctx, db)
	if err != nil {
		return err
	}

	handler := api.NewHandler(api.Deps{Briefs: briefs, BrandData: branddata.NewReader(db), Log: log})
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
