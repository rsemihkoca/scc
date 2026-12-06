package provider

import (
	"context"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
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
	handler := New(ch, cfg, time.Now).Handler()
	if endpoint := os.Getenv("TRACE_ENDPOINT"); endpoint != "" { // the caller's traceparent continues here
		if exp, err := otlptracehttp.New(context.Background(), otlptracehttp.WithEndpoint(endpoint), otlptracehttp.WithInsecure()); err == nil {
			otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp),
				sdktrace.WithResource(resource.NewSchemaless(attribute.String("service.name", "mock-"+ch.Name+"-provider")))))
			otel.SetTextMapPropagator(propagation.TraceContext{})
			handler = otelhttp.NewHandler(handler, "provider.receive")
		}
	}
	srv := &http.Server{Addr: ":" + port, Handler: handler, ReadHeaderTimeout: 5 * time.Second}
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
