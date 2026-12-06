package planning

import (
	"strings"
	"sync"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner"
)

// auditLog collects every raw AI answer of one attempt (calls may run in parallel); it is stored
// with the attempt.
type auditLog struct {
	mu    sync.Mutex
	model string
	raw   strings.Builder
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
