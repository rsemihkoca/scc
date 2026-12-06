package planner

import (
	"context"
	"errors"
	"go.opentelemetry.io/otel/attribute"
	"time"

	"scc/brief-service/observe"
)

// Measured counts and times every model call (decorator, like Recording).
type Measured struct {
	Inner Model
}

func (m Measured) Complete(ctx context.Context, c Call, in Input) (Raw, error) {
	start := time.Now()
	ctx, span := observe.Start(ctx, observe.OpAICall, attribute.String("call", c.Name))
	raw, err := m.Inner.Complete(ctx, c, in)
	span.SetAttributes(attribute.String("model", raw.Model), attribute.Int("answer_chars", len(raw.Text)))
	observe.End(span, err)
	measure(c, err, start)
	return raw, err
}

func (m Measured) Stream(ctx context.Context, c Call, in Input, onText func(string)) (raw Raw, err error) {
	start := time.Now()
	ctx, span := observe.Start(ctx, observe.OpAICall, attribute.String("call", c.Name), attribute.Bool("stream", true))
	defer func() { observe.End(span, err) }()
	if s, ok := m.Inner.(Streamer); ok {
		raw, err = s.Stream(ctx, c, in, onText)
	} else {
		raw, err = m.Inner.Complete(ctx, c, in)
		onText(raw.Text)
	}
	measure(c, err, start)
	return raw, err
}

func measure(c Call, err error, start time.Time) {
	result := "ok"
	var unusable *UnusableError
	switch {
	case errors.As(err, &unusable):
		result = "unusable"
	case err != nil:
		result = "unavailable"
	}
	observe.AICalls.WithLabelValues(c.Name, result).Inc()
	observe.AISeconds.WithLabelValues(c.Name).Observe(time.Since(start).Seconds())
}
