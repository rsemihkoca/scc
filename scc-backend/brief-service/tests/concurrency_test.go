package tests

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"scc/brief-service/brief"
	"scc/brief-service/planner"
	"scc/brief-service/planning"
)

// Two marketers (or two tabs) on one brief. Found by exploratory testing (scc-docs/reviews/
// 2026-12-06-audience-qa): a replan and an answer racing left a brief showing an older version's
// plan, and "Try again" during the first attempt started a second paid AI run.

// gate holds the AI's first reading until the test lets it go.
type gate struct {
	planner.Model
	entered, release chan struct{}
}

func (g gate) Complete(ctx context.Context, c planner.Call, in planner.Input) (planner.Raw, error) {
	if c.Name == planner.ReadCall.Name {
		g.entered <- struct{}{}
		<-g.release
	}
	return g.Model.Complete(ctx, c, in)
}

func TestWhileABriefIsPlannedNobodyStartsASecondAttempt(t *testing.T) {
	svc, ai := newPlanning(t, reads(when("", readyReading)), rules(when("", caseRule)))
	g := gate{Model: ai, entered: make(chan struct{}), release: make(chan struct{})}
	svc.Planner = planner.Planner{Model: g}
	ctx := context.Background()

	done := make(chan planning.View)
	go func() {
		v, err := svc.Create(ctx, "Son 30 günde sepete ekleyip almayan İstanbullular")
		require.NoError(t, err)
		done <- v
	}()
	<-g.entered
	list, err := svc.Briefs.List(ctx, 1)
	require.NoError(t, err)
	id := list[0].ID

	// Another tab opens the brief: it sees "planning", not an error with a retry button.
	v, err := svc.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, planning.StatusPlanning, v.Plan.Status)
	// ...and cannot start a second attempt.
	_, err = svc.Replan(ctx, id)
	require.ErrorIs(t, err, planning.ErrBusy)
	_, err = svc.Answer(ctx, id, planning.AnswerRequest{PlanID: v.Plan.ID})
	require.ErrorIs(t, err, planning.ErrBusy)

	close(g.release)
	final := <-done
	require.Equal(t, planning.StatusReady, final.Plan.Status)
	require.Len(t, ai.ReadCalls, 1, "one paid reading")
}

// A brief with an answer is not planned again: the marketer's audience does not change behind
// their back, and a replan cannot move a ready brief back to questions.
func TestOnlyAFailedAttemptCanBeRetried(t *testing.T) {
	svc, _ := newPlanning(t, reads(when("", readyReading)), rules(when("", caseRule)))
	v, err := svc.Create(context.Background(), "İstanbul")
	require.NoError(t, err)
	require.Equal(t, planning.StatusReady, v.Plan.Status)
	_, err = svc.Replan(context.Background(), v.Brief.ID)
	require.ErrorIs(t, err, planning.ErrNotRetryable)
}

// An attempt for an old version is never stored over a newer one.
func TestAPlanForAnOldVersionIsNotStored(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	b, err := s.Create(ctx, "VIP", time.Now(), placeholder())
	require.NoError(t, err)
	_, err = s.AddVersion(ctx, b.ID, 1, "VIP (Clarified: a → b)", brief.FromClarification, time.Now(), placeholder())
	require.NoError(t, err)

	old := placeholder()
	old.BriefVersion = 1
	old.Result = json.RawMessage(`{"status":"error","error":"late"}`)
	_, err = s.Record(ctx, b.ID, old, brief.QuestionsAsked)
	require.ErrorIs(t, err, brief.ErrStaleVersion)
	p, err := s.LatestPlan(ctx, b.ID)
	require.NoError(t, err)
	require.Equal(t, 2, p.BriefVersion)
}

// An attempt the previous process did not finish is recorded as failed at startup, so it can be
// retried; nobody waits for it.
func TestInterruptedAttemptsBecomeRetryableAtStartup(t *testing.T) {
	svc, _ := newPlanning(t, reads(when("", readyReading)), rules(when("", caseRule)))
	ctx := context.Background()
	planning := placeholder()
	planning.Status = "planning"
	planning.Result = json.RawMessage(`{"status":"planning","since":"2026-12-06T10:00:00Z"}`)
	b, err := svc.Briefs.Create(ctx, "İstanbul", time.Now(), planning)
	require.NoError(t, err)

	require.NoError(t, svc.RecoverInterrupted(ctx))
	v, err := svc.Get(ctx, b.ID)
	require.NoError(t, err)
	require.Equal(t, "error", v.Plan.Status)
	v, err = svc.Replan(ctx, b.ID)
	require.NoError(t, err)
	require.Equal(t, "ready", v.Plan.Status)
}

// In background mode (the service's), creating returns at once with the brief "planning" and its
// progress; the attempt finishes on its own and a later read shows the result.
func TestCreateReturnsAtOnceAndTheAttemptFinishesOnItsOwn(t *testing.T) {
	svc, ai := newPlanning(t, reads(when("", readyReading)), rules(when("", caseRule)))
	g := gate{Model: ai, entered: make(chan struct{}), release: make(chan struct{})}
	svc.Planner = planner.Planner{Model: g}
	svc.Background = true
	ctx := context.Background()

	v, err := svc.Create(ctx, "Son 30 günde sepete ekleyip almayan İstanbullular")
	require.NoError(t, err)
	require.Equal(t, planning.StatusPlanning, v.Plan.Status, "returned before the AI answered")
	<-g.entered
	now, err := svc.Get(ctx, v.Brief.ID)
	require.NoError(t, err)
	o, err := planning.UnmarshalOutcome(now.Plan.Result)
	require.NoError(t, err)
	require.Equal(t, "reading", o.(planning.Planning).Progress.Step, "readers see where it is")
	_, err = svc.Replan(ctx, v.Brief.ID)
	require.ErrorIs(t, err, planning.ErrBusy)

	close(g.release)
	require.Eventually(t, func() bool {
		v, err := svc.Get(ctx, v.Brief.ID)
		return err == nil && v.Plan.Status == planning.StatusReady
	}, 5*time.Second, 20*time.Millisecond)
}
