package validate

import (
	"time"

	"github.com/rsemihkoca/scc/scc-backend/dsl/issue"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Earliest is the earliest date a window may start: older than any data we hold.
var Earliest = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// WindowsAreReal: a window resolves to a real period that has already started, with valid dates.
type WindowsAreReal struct{}

func (WindowsAreReal) Name() string       { return "windows are real past periods" }
func (WindowsAreReal) Stage() issue.Stage { return issue.StageSemantic }

func (WindowsAreReal) Validate(r rule.Rule, c Context) []issue.Issue {
	var out []issue.Issue
	add := func(i int, code issue.Code, format string, a ...any) {
		out = append(out, issue.New(issue.StageSemantic, code, issue.At(i, "window"), format, a...))
	}
	windows(r, func(i int, w rule.Window) {
		b, ok := w.(rule.Between)
		if !ok {
			return
		}
		from, errF := b.From.Time(c.Location)
		to, errT := b.To.Time(c.Location)
		switch {
		case errF != nil || errT != nil:
			add(i, issue.OutOfRange, "dates must be YYYY-MM-DD")
		case from.After(to):
			add(i, issue.Contradiction, "from %s is after to %s", b.From, b.To)
		case from.Before(Earliest):
			add(i, issue.OutOfRange, "from %s is before %s", b.From, Earliest.Format(rule.DateLayout))
		case from.After(c.Now):
			add(i, issue.OutOfRange, "the window starts in the future (%s)", b.From)
		}
	})
	return out
}
