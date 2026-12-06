package tests

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner/plannertest"
	"github.com/rsemihkoca/scc/scc-backend/dsl/catalog"
)

// D18: every model answer is recorded, and without an API key the recorded answers are replayed for
// exactly the same call; anything else is "AI unavailable", never a guess.
func TestRecordedAnswersAreReplayedForTheSameCallOnly(t *testing.T) {
	dir := t.TempDir()
	ai := &plannertest.Scripted{Reads: reads(when("", readyReading)), Rules: rules(when("", caseRule))}
	rec := planner.Planner{Model: &planner.Recording{Inner: ai, Dir: dir}}
	in := planner.Input{Brief: "İstanbul'daki kadınlar", Catalog: catalog.CRM(catalog.Values{}), Now: time.Now(), Location: time.UTC}
	ctx := context.Background()
	_, err := rec.Read(ctx, in)
	require.NoError(t, err)
	_, err = rec.Rule(ctx, in)
	require.NoError(t, err)

	loaded, err := planner.LoadReplay(dir)
	require.NoError(t, err)
	require.Equal(t, 2, loaded.Len())
	replay := planner.Planner{Model: loaded}
	r, err := replay.Read(ctx, in)
	require.NoError(t, err)
	require.Equal(t, planner.Ready, r.Value.Status())
	rule, err := replay.Rule(ctx, in)
	require.NoError(t, err)
	require.JSONEq(t, caseRule, string(rule.Value))

	other := in
	other.Brief = "Ankara'daki kadınlar"
	_, err = replay.Read(ctx, other)
	require.ErrorIs(t, err, planner.ErrUnavailable)
	retry := in
	retry.Problems = []string{"x"}
	_, err = replay.Rule(ctx, retry)
	require.ErrorIs(t, err, planner.ErrUnavailable, "a retry with problems is a different call")
}
