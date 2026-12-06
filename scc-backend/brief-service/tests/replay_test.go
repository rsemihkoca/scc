package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"scc/brief-service/planner"
	"scc/brief-service/planner/plannertest"
	"scc/dsl/catalog"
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

// Without a key the recorded message is handed over in pieces, as the model writes it: the
// previews fill in the same way, and the answer decodes the same.
func TestARecordedMessageIsReplayedAsAStream(t *testing.T) {
	dir := t.TempDir()
	ai := &plannertest.Scripted{Messages: []plannertest.Script{{JSON: messageJSON}}}
	in := planner.Input{Brief: "İstanbul'daki kadınlar", Catalog: catalog.CRM(catalog.Values{}), Now: time.Now(), Location: time.UTC}
	ctx := context.Background()
	_, err := planner.Planner{Model: &planner.Recording{Inner: ai, Dir: dir}}.Message(ctx, in, func(string) {})
	require.NoError(t, err)

	loaded, err := planner.LoadReplay(dir)
	require.NoError(t, err)
	var pieces []string
	m, err := planner.Planner{Model: loaded}.Message(ctx, in, func(p string) { pieces = append(pieces, p) })
	require.NoError(t, err)
	require.Greater(t, len(pieces), 3, "in pieces, not at once")
	require.Equal(t, messageJSON, strings.Join(pieces, ""))
	require.NotEmpty(t, m.Value.SMS)
}
