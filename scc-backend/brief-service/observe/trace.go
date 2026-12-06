package observe

import (
	"context"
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

// Tracing, end to end (OpenTelemetry; the traces go to Jaeger in docker compose). One trace follows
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

// SetupTracing exports spans over OTLP/HTTP to endpoint (e.g. "jaeger:4318"); "" keeps tracing
// local (ids still exist and are logged; nothing is exported: tests). Returns the flush on exit.
func SetupTracing(ctx context.Context, endpoint, service string, log *slog.Logger) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	opts := []sdktrace.TracerProviderOption{
		sdktrace.WithResource(resource.NewSchemaless(semconv.ServiceName(service))),
	}
	if endpoint != "" {
		exp, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpoint(endpoint), otlptracehttp.WithInsecure())
		if err != nil {
			return nil, err
		}
		opts = append(opts, sdktrace.WithBatcher(exp, sdktrace.WithBatchTimeout(time.Second)))
		log.Info("tracing to", "endpoint", endpoint)
	}
	tp := sdktrace.NewTracerProvider(opts...)
	otel.SetTracerProvider(tp)
	tracer = tp.Tracer("scc/brief-service")
	return tp.Shutdown, nil
}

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
	return h.Handler.Handle(ctx, r)
}

func (h LogHandler) WithAttrs(a []slog.Attr) slog.Handler { return LogHandler{h.Handler.WithAttrs(a)} }
func (h LogHandler) WithGroup(n string) slog.Handler      { return LogHandler{h.Handler.WithGroup(n)} }
