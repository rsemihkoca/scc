package planner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Recording keeps every answer of the model, independent of the database (D18): one JSON line per
// call in Dir/<day>.jsonl. Resetting the database never loses them; they become test cases and
// the source of a replaying planner. Briefs only: no customer data reaches the planner.
type Recording struct {
	Inner Planner
	Dir   string

	mu sync.Mutex
}

// Recorded is one line of a recording.
type Recorded struct {
	At            time.Time `json:"at"`
	Call          string    `json:"call"` // read | rule
	PromptVersion string    `json:"prompt_version"`
	Model         string    `json:"model"`
	Brief         string    `json:"brief"`
	FinalRound    bool      `json:"final_round"`
	Problems      []string  `json:"problems"`
	Raw           string    `json:"raw"`
	Error         string    `json:"error"`
	DurationMS    int64     `json:"duration_ms"`
}

func (r *Recording) Read(ctx context.Context, in Input) (Answer[Reading], error) {
	start := time.Now()
	a, err := r.Inner.Read(ctx, in)
	r.write("read", in, a.Model, a.Raw, err, start)
	return a, err
}

func (r *Recording) Rule(ctx context.Context, in Input) (Answer[json.RawMessage], error) {
	start := time.Now()
	a, err := r.Inner.Rule(ctx, in)
	r.write("rule", in, a.Model, a.Raw, err, start)
	return a, err
}

// write never fails the call: a recording problem is not the marketer's problem.
func (r *Recording) write(call string, in Input, model, raw string, err error, start time.Time) {
	rec := Recorded{At: start.UTC(), Call: call, PromptVersion: PromptVersion, Model: model, Brief: in.Brief,
		FinalRound: in.FinalRound, Problems: in.Problems, Raw: raw, DurationMS: time.Since(start).Milliseconds()}
	if rec.Problems == nil {
		rec.Problems = []string{}
	}
	if err != nil {
		rec.Error = err.Error()
	}
	line, mErr := json.Marshal(rec)
	if mErr != nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	f, oErr := os.OpenFile(filepath.Join(r.Dir, start.UTC().Format("2006-01-02")+".jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if oErr != nil {
		return
	}
	defer f.Close()
	f.Write(append(line, '\n'))
}
