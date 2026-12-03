// Command gateway is the single entry point: UI, session → brand, and forwarding to that brand's cell.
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

	"github.com/rsemihkoca/scc/scc-backend/internal/gateway"
	"github.com/rsemihkoca/scc/scc-backend/internal/identity"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cells, err := gateway.ParseCells(os.Getenv("CELLS"))
	if err != nil {
		return err
	}
	// Without SESSION_KEY a random key is used: sessions end when the gateway restarts.
	sessions := identity.NewSessions(os.Getenv("SESSION_KEY"), 12*time.Hour)

	srv := &http.Server{
		Addr:              ":" + envOr("PORT", "8080"),
		Handler:           gateway.New(cells, sessions, envOr("STATIC_DIR", "/srv/www"), log),
		ReadHeaderTimeout: 5 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", srv.Addr, "cells", len(cells))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
	}()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(sctx)
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
