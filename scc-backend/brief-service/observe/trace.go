package observe

import (
	"errors"
	"sync/atomic"

	"context"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	otelprom "go.opentelemetry.io/contrib/bridges/prometheus"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

// Tracing, end to end (OpenTelemetry; traces, logs and metrics go to Grafana LGTM in docker compose). One trace follows
// a request through every step it causes: the HTTP request, the planning attempt and each AI call,
// the counting; approval; and, across the queue, each delivery and its provider calls (the trace
// context travels inside the job). Operations are a closed list, each with the context it must
// carry (as in H28's observability contract): a span without it records a context_missing event.

// Op is a traced operation.
type Op string

const (
	OpPlanAttempt Op = "plan.attempt"      // brief_id, version
	OpAICall      Op = "ai.call"           // call
	OpEvaluate    Op = "audience.evaluate" // detail
	OpGenerate    Op = "campaign.generate" // campaign_id
	OpApprove     Op = "campaign.approve"  // campaign_id
	OpEnqueue     Op = "sending.enqueue"   // campaign_id
	OpDeliver     Op = "sending.deliver"   // delivery_id, campaign_id, channel
)

var required = map[Op][]attribute.Key{
	OpPlanAttempt: {"brief_id", "version"},
	OpAICall:      {"call"},
	OpEvaluate:    {"detail"},
	OpGenerate:    {"campaign_id"},
	OpApprove:     {"campaign_id"},
	OpEnqueue:     {"campaign_id"},
	OpDeliver:     {"delivery_id"}, // campaign_id and channel are added once the row is read
}

var tracer = otel.Tracer("scc/brief-service")

// Start starts a span for op. End it with End.
func Start(ctx context.Context, op Op, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return start(ctx, op, attrs)
}

// StartLinked starts op as its own trace, linked to the one in c: a campaign's thousands of
// deliveries are not one giant trace, and each still points at the approval that caused it.
func StartLinked(ctx context.Context, op Op, c Carrier, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	from := trace.SpanContextFromContext(Continue(context.Background(), c))
	if !from.IsValid() {
		return start(ctx, op, attrs)
	}
	return start(ctx, op, attrs, trace.WithNewRoot(), trace.WithLinks(trace.Link{SpanContext: from}))
}

func start(ctx context.Context, op Op, attrs []attribute.KeyValue, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	if u := User(ctx); u != "" {
		attrs = append(attrs, attribute.String("user.id", u))
	}
	if b := Brief(ctx); b != "" && !has(attrs, "brief_id") {
		attrs = append(attrs, BriefAttr(b))
	}
	ctx, span := tracer.Start(ctx, string(op), append(opts, trace.WithAttributes(attrs...))...)
	for _, k := range required[op] {
		if !has(attrs, k) {
			span.AddEvent("context_missing", trace.WithAttributes(attribute.String("key", string(k))))
		}
	}
	return ctx, span
}

// End ends a span, marking it failed when err is set.
func End(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

func has(attrs []attribute.KeyValue, k attribute.Key) bool {
	for _, a := range attrs {
		if a.Key == k {
			return true
		}
	}
	return false
}

// TraceID is the current trace's id ("" outside a trace): stored with plans, approvals and provider
// calls, so data and traces point at each other.
func TraceID(ctx context.Context) string {
	if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
		return sc.TraceID().String()
	}
	return ""
}

// Carrier is the trace context as plain strings, to travel where a context cannot (a queued job).
type Carrier map[string]string

// Inject writes ctx's trace into a carrier; Continue reads it back in the job.
func Inject(ctx context.Context) Carrier {
	c := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, c)
	return Carrier(c)
}

func Continue(ctx context.Context, c Carrier) context.Context {
	return otel.GetTextMapPropagator().Extract(ctx, propagation.MapCarrier(c))
}

// Telemetry is what the service sends to the observability stack (Grafana LGTM in docker compose:
// Tempo for traces, Loki for logs, Prometheus for metrics, one UI): Logs is where log records go
// besides stdout, Shutdown flushes everything on exit.
type Telemetry struct {
	Logs     slog.Handler
	Shutdown func(context.Context) error
}

// Setup sends traces, logs and metrics over OTLP/HTTP to endpoint (e.g. "lgtm:4318"). An empty
// endpoint keeps everything local (trace ids still exist and are logged; nothing is sent: tests).
// Metrics are the Prometheus ones (/metrics), pushed every 10 s through the Prometheus bridge.
func Setup(ctx context.Context, endpoint, service string) (Telemetry, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	res := resource.NewSchemaless(semconv.ServiceName(service))
	if endpoint == "" {
		tp := sdktrace.NewTracerProvider(sdktrace.WithResource(res))
		otel.SetTracerProvider(tp)
		tracer = tp.Tracer("scc/" + service)
		return Telemetry{Logs: slog.DiscardHandler, Shutdown: tp.Shutdown}, nil
	}
	spans, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpoint(endpoint), otlptracehttp.WithInsecure())
	if err != nil {
		return Telemetry{}, err
	}
	logs, err := otlploghttp.New(ctx, otlploghttp.WithEndpoint(endpoint), otlploghttp.WithInsecure())
	if err != nil {
		return Telemetry{}, err
	}
	metrics, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpoint(endpoint), otlpmetrichttp.WithInsecure())
	if err != nil {
		return Telemetry{}, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithBatcher(spans, sdktrace.WithBatchTimeout(time.Second)))
	lp := sdklog.NewLoggerProvider(sdklog.WithResource(res), sdklog.WithProcessor(sdklog.NewBatchProcessor(logs)))
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithResource(res), sdkmetric.WithReader(
		sdkmetric.NewPeriodicReader(metrics, sdkmetric.WithInterval(10*time.Second), sdkmetric.WithProducer(otelprom.NewMetricProducer()))))
	otel.SetTracerProvider(tp)
	tracer = tp.Tracer("scc/" + service)
	return Telemetry{
		Logs: infoAndUp{otelslog.NewHandler("scc/"+service, otelslog.WithLoggerProvider(lp))},
		Shutdown: func(ctx context.Context) error {
			return errors.Join(tp.Shutdown(ctx), lp.Shutdown(ctx), mp.Shutdown(ctx))
		},
	}, nil
}

// infoAndUp keeps debug lines (River's heartbeat) out of the log store, as stdout does.
type infoAndUp struct{ slog.Handler }

func (h infoAndUp) Enabled(ctx context.Context, l slog.Level) bool {
	return l >= slog.LevelInfo && h.Handler.Enabled(ctx, l)
}

func (h infoAndUp) WithAttrs(a []slog.Attr) slog.Handler { return infoAndUp{h.Handler.WithAttrs(a)} }
func (h infoAndUp) WithGroup(n string) slog.Handler      { return infoAndUp{h.Handler.WithGroup(n)} }

// ---- who: the user behind a request (X-User until there is a login) -----------------------

type userKey struct{}

// WithUser puts the acting user in ctx; logs and spans carry it.
func WithUser(ctx context.Context, user string) context.Context {
	return context.WithValue(ctx, userKey{}, user)
}

// User is the acting user, "" if none.
func User(ctx context.Context) string {
	u, _ := ctx.Value(userKey{}).(string)
	return u
}

// ---- which brief: everything a brief causes carries its id (logs, spans, deliveries) ---------

type briefKey struct{}

// briefHolder lets the request log line (written outside the handler) learn the brief the
// handler found.
type briefHolder struct{ uid atomic.Value }

// WithBrief marks ctx as work for the brief with public id uid (the UUID the UI shows): every
// log line and span under it carries brief_id = uid.
func WithBrief(ctx context.Context, uid string) context.Context {
	if uid == "" {
		return ctx
	}
	if h, ok := ctx.Value(briefHolderKey{}).(*briefHolder); ok {
		h.uid.Store(uid)
	}
	trace.SpanFromContext(ctx).SetAttributes(BriefAttr(uid))
	return context.WithValue(ctx, briefKey{}, uid)
}

type briefHolderKey struct{}

// BriefAttr is brief_id (the brief's public id) as a span attribute.
func BriefAttr(uid string) attribute.KeyValue { return attribute.String("brief_id", uid) }

// Brief is the public id of the brief ctx works for, "" if none.
func Brief(ctx context.Context) string {
	if uid, ok := ctx.Value(briefKey{}).(string); ok {
		return uid
	}
	if h, ok := ctx.Value(briefHolderKey{}).(*briefHolder); ok {
		uid, _ := h.uid.Load().(string)
		return uid
	}
	return ""
}

// ---- logs that carry the trace and the user ------------------------------------------------

// LogHandler adds trace_id, span_id and user to every record logged with a context.
type LogHandler struct{ slog.Handler }

func (h LogHandler) Handle(ctx context.Context, r slog.Record) error {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		r.AddAttrs(slog.String("trace_id", sc.TraceID().String()), slog.String("span_id", sc.SpanID().String()))
	}
	if u := User(ctx); u != "" {
		r.AddAttrs(slog.String("user", u))
	}
	if b := Brief(ctx); b != "" {
		r.AddAttrs(slog.String("brief_id", b))
	}
	return h.Handler.Handle(ctx, r)
}

func (h LogHandler) WithAttrs(a []slog.Attr) slog.Handler { return LogHandler{h.Handler.WithAttrs(a)} }
func (h LogHandler) WithGroup(n string) slog.Handler      { return LogHandler{h.Handler.WithGroup(n)} }
