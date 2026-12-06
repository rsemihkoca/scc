package planning

import (
	"strings"
	"sync"

	"scc/brief-service/planner"
)

// auditLog collects every raw AI answer of one attempt (calls may run in parallel); it is stored
// with the attempt. It also holds where the attempt is (AttemptProgress), read by anyone viewing the brief
// meanwhile.
type auditLog struct {
	mu       sync.Mutex
	model    string
	raw      strings.Builder
	progress AttemptProgress
}

// AttemptProgress is where a running attempt is: its step and, while options are counted, how many of
// them are done.
type AttemptProgress struct {
	Step  string `json:"step" enum:"reading,writing_rule,counting,counting_options"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

func (l *auditLog) at(step string, total int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.progress = AttemptProgress{Step: step, Total: total}
}

func (l *auditLog) optionDone() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.progress.Done++
}

func (l *auditLog) now() AttemptProgress {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.progress
}

func (l *auditLog) add(model, raw string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if model != "" {
		l.model = model
	}
	if raw != "" {
		l.raw.WriteString(raw)
		l.raw.WriteString("\n")
	}
}

func (l *auditLog) answer() planner.Answer[string] {
	l.mu.Lock()
	defer l.mu.Unlock()
	return planner.Answer[string]{Model: l.model, Raw: l.raw.String()}
}
