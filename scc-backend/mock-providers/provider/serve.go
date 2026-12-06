package provider

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

// Serve runs one provider service. Configuration from the environment (rates as shares 0..1):
// FAIL_RATE, THROTTLE_RATE, TIMEOUT_RATE, RATE_LIMIT, RETRY_AFTER, MAX_LATENCY, TIMEOUT_DELAY, SEED,
// PORT. Unset values take Default. Tests change it at runtime with POST /reset.
func config() Config {
	cfg := Default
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
	return cfg
}

func Serve(ch Channel) {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	cfg := config()
	slog.Info("mock "+ch.Name+" provider listening", "port", port, "config", cfg)
	srv := &http.Server{Addr: ":" + port, Handler: New(ch, cfg, time.Now).Handler(), ReadHeaderTimeout: 5 * time.Second}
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
