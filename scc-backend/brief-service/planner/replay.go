package planner

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Replay answers from recorded model answers (D18) instead of calling the model: without an API key,
// `docker compose up` still plans every brief that was ever recorded (the start screen's examples,
// the eval cases) with the model's real answers. A brief never recorded is "AI unavailable".
// Answers are matched on the exact call: kind, brief text, final round and the problems sent back.
type Replay struct {
	answers map[string]string // key -> raw answer; the latest recording wins
}

// ErrNotRecorded: replay mode has no answer for this call. It is an ErrUnavailable.
var ErrNotRecorded = fmt.Errorf("%w: no API key, and this exact brief has no recorded answer", ErrUnavailable)

// LoadReplay reads every *.jsonl recording in dir.
func LoadReplay(dir string) (*Replay, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	slices.Sort(files) // by day: later recordings overwrite earlier ones
	r := &Replay{answers: map[string]string{}}
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			return nil, err
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 1<<24)
		for sc.Scan() {
			var rec Recorded
			if json.Unmarshal(sc.Bytes(), &rec) != nil || rec.Call == "" || rec.Error != "" || rec.Raw == "" {
				continue // other files (plan exports) or failed calls
			}
			r.answers[replayKey(rec.Call, rec.Brief, rec.FinalRound, rec.Problems)] = rec.Raw
		}
		f.Close()
		if err := sc.Err(); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
	}
	return r, nil
}

// Len is how many answers can be replayed.
func (r *Replay) Len() int { return len(r.answers) }

func replayKey(call, brief string, final bool, problems []string) string {
	return fmt.Sprintf("%s\x00%s\x00%t\x00%s", call, brief, final, strings.Join(problems, "\x00"))
}

func (r *Replay) find(call string, in Input) (string, error) {
	raw, ok := r.answers[replayKey(call, in.Brief, in.FinalRound, in.Problems)]
	if !ok {
		return "", ErrNotRecorded
	}
	return raw, nil
}

func (r *Replay) Read(_ context.Context, in Input) (Answer[Reading], error) {
	raw, err := r.find("read", in)
	if err != nil {
		return Answer[Reading]{}, err
	}
	a := Answer[Reading]{Model: "replay", Raw: raw}
	a.Value, err = DecodeReading([]byte(raw))
	return a, err
}

func (r *Replay) Rule(_ context.Context, in Input) (Answer[json.RawMessage], error) {
	raw, err := r.find("rule", in)
	if err != nil {
		return Answer[json.RawMessage]{}, err
	}
	return Answer[json.RawMessage]{Value: json.RawMessage(raw), Model: "replay", Raw: raw}, nil
}
