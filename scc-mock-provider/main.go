// The mock SMS/email provider service. Configuration from the environment (rates as shares 0..1):
// FAIL_RATE, THROTTLE_RATE, TIMEOUT_RATE, RATE_LIMIT, RETRY_AFTER, MAX_LATENCY, TIMEOUT_DELAY,
// SEED, PORT. Unset values take provider.Default. Tests change it at runtime with POST /reset.
package main

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/rsemihkoca/scc/scc-mock-provider/provider"
)

func main() {
	cfg := provider.Default
	num(&cfg.FailRate, "FAIL_RATE")
	num(&cfg.ThrottleRate, "THROTTLE_RATE")
	num(&cfg.TimeoutRate, "TIMEOUT_RATE")
	dur(&cfg.RetryAfter, "RETRY_AFTER")
	dur(&cfg.MaxLatency, "MAX_LATENCY")
	dur(&cfg.TimeoutDelay, "TIMEOUT_DELAY")
	if v, err := strconv.Atoi(os.Getenv("RATE_LIMIT")); err == nil {
		cfg.RateLimit = v
	}
	if v, err := strconv.ParseUint(os.Getenv("SEED"), 10, 64); err == nil {
		cfg.Seed = v
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	p := provider.New(cfg, time.Now)
	slog.Info("mock provider listening", "port", port, "config", cfg)
	srv := &http.Server{Addr: ":" + port, Handler: p.Handler(), ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("stopped", "err", err)
		os.Exit(1)
	}
}

func num(dst *float64, name string) {
	if v, err := strconv.ParseFloat(os.Getenv(name), 64); err == nil {
		*dst = v
	}
}

func dur(dst *time.Duration, name string) {
	if v, err := time.ParseDuration(os.Getenv(name)); err == nil {
		*dst = v
	}
}
