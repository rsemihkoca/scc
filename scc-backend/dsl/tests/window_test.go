package tests

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/dsl/compile"
	"github.com/rsemihkoca/scc/scc-backend/dsl/rule"
)

// Calendar words are resolved by code in the user's zone (D14). Reference: Saturday 5 Dec 2026,
// 21:30 Istanbul (18:30 UTC).
func TestWindowsResolveInTheUsersZone(t *testing.T) {
	ist, err := time.LoadLocation("Europe/Istanbul")
	require.NoError(t, err)
	now := time.Date(2026, 12, 5, 21, 30, 0, 0, ist)
	at := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, ist) }

	cases := []struct {
		name     string
		window   rule.Window
		from, to time.Time
		toNow    bool // the interval ends at the reference moment (inclusive)
	}{
		{"ever", rule.Ever{}, time.Time{}, now, true},
		{"last 30 days", rule.LastDays{Days: 30}, now.Add(-30 * 24 * time.Hour), now, true},
		{"today", rule.Calendar{Period: rule.Today}, at(2026, 12, 5), now, true},
		{"yesterday", rule.Calendar{Period: rule.Yesterday}, at(2026, 12, 4), at(2026, 12, 5), false},
		{"this week (from Monday)", rule.Calendar{Period: rule.ThisWeek}, at(2026, 11, 30), now, true},
		{"last week", rule.Calendar{Period: rule.LastWeek}, at(2026, 11, 23), at(2026, 11, 30), false},
		{"this month", rule.Calendar{Period: rule.ThisMonth}, at(2026, 12, 1), now, true},
		{"last month", rule.Calendar{Period: rule.LastMonth}, at(2026, 11, 1), at(2026, 12, 1), false},
		{"this year", rule.Calendar{Period: rule.ThisYear}, at(2026, 1, 1), now, true},
		{"last year", rule.Calendar{Period: rule.LastYear}, at(2025, 1, 1), at(2026, 1, 1), false},
		{"between, both dates included", rule.Between{From: "2026-02-19", To: "2026-03-19"}, at(2026, 2, 19), at(2026, 3, 20), false},
		{"between, ending today, stops now", rule.Between{From: "2026-12-01", To: "2026-12-05"}, at(2026, 12, 1), now, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			i, err := rule.Resolve(c.window, now, ist)
			require.NoError(t, err)
			require.True(t, c.from.Equal(i.From), "from %v, want %v", i.From, c.from)
			require.True(t, c.to.Equal(i.To), "to %v, want %v", i.To, c.to)
			require.Equal(t, c.toNow, i.ToInclusive)
		})
	}
}

func TestIntervalsContain(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	r := func(w rule.Window) rule.Interval { i, _ := rule.Resolve(w, now, time.UTC); return i }
	require.True(t, r(rule.LastDays{Days: 7}).Within(r(rule.LastDays{Days: 30})))
	require.False(t, r(rule.LastDays{Days: 30}).Within(r(rule.LastDays{Days: 7})))
	require.True(t, r(rule.LastDays{Days: 30}).Within(r(rule.Ever{})))
	require.False(t, r(rule.Ever{}).Within(r(rule.LastDays{Days: 30})))
	require.True(t, r(rule.Calendar{Period: rule.LastMonth}).Within(r(rule.LastDays{Days: 40})))
}

// On 29 February, "N years ago" is 28 February in a year without one, so no one is counted a
// day early.
func TestYearsBeforeOnALeapDay(t *testing.T) {
	leap := time.Date(2028, 2, 29, 10, 0, 0, 0, time.UTC)
	require.Equal(t, time.Date(2010, 2, 28, 0, 0, 0, 0, time.UTC), compile.YearsBefore(leap, 18))
	require.Equal(t, time.Date(2012, 2, 29, 0, 0, 0, 0, time.UTC), compile.YearsBefore(leap, 16))
	require.Equal(t, time.Date(2008, 12, 5, 0, 0, 0, 0, time.UTC), compile.YearsBefore(time.Date(2026, 12, 5, 21, 0, 0, 0, time.UTC), 18))
}
