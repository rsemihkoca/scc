package tests

import (
	"context"
	"errors"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
	"time"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/budget"
)

func newStore(t *testing.T) *brief.Store {
	t.Helper()
	return brief.NewStore(freshDB(t, "brief/init/01-schema.sql"))
}

func TestBriefText(t *testing.T) {
	cases := []struct {
		name, in, want string
		ok             bool
	}{
		{"case example", "Son 30 günde sepete ekleyip almayanlara hatırlatma", "Son 30 günde sepete ekleyip almayanlara hatırlatma", true},
		{"surrounding spaces are trimmed", "  hello \n", "hello", true},
		{"empty", "", "", false},
		{"only spaces", "   \n\t ", "", false},
		{"exactly the limit (runes, not bytes)", strings.Repeat("ş", 2000), strings.Repeat("ş", 2000), true},
		{"one over the limit", strings.Repeat("a", 2001), "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := brief.CleanText(c.in)
			if c.ok && (err != nil || got != c.want) {
				t.Fatalf("got %q, %v", got, err)
			}
			if !c.ok && !errors.Is(err, brief.ErrInvalidText) {
				t.Fatalf("got %v, want ErrInvalidText", err)
			}
		})
	}
}

func TestLifecycle(t *testing.T) {
	cases := []struct {
		from, to brief.Status
		ok       bool
	}{
		{brief.Draft, brief.Clarifying, true},
		{brief.Draft, brief.AudienceReady, true},
		{brief.Draft, brief.Rejected, true},
		{brief.Clarifying, brief.AudienceReady, true},
		{brief.AudienceReady, brief.Draft, false}, // a planned brief never goes back to draft
		{brief.Rejected, brief.Draft, false},
		{brief.Draft, "sent", false},
	}
	for _, c := range cases {
		if got := c.from.CanMoveTo(c.to); got != c.ok {
			t.Errorf("%s -> %s: got %v, want %v", c.from, c.to, got, c.ok)
		}
	}
}

func TestAnswersBecomeTheNextVersionText(t *testing.T) {
	got := brief.WithAnswers("VIP müşterilere duyur", []brief.Answer{{Question: "VIP kim?", Choice: "son 12 ayda 5.000 TL üzeri harcayanlar"}})
	want := "VIP müşterilere duyur\n(Clarified: VIP kim? → son 12 ayda 5.000 TL üzeri harcayanlar)"
	if got != want {
		t.Fatalf("got %q", got)
	}
}

func TestNewBriefIsAStoredDraft(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

	created, err := s.Create(ctx, "  Win back skincare customers  ", now, placeholder())
	if err != nil {
		t.Fatal(err)
	}
	if created.Status != brief.Draft || created.Version != 1 || created.Text != "Win back skincare customers" || !created.CreatedAt.Equal(now) {
		t.Fatalf("created = %+v", created)
	}
	got, err := s.Get(ctx, created.ID)
	if err != nil || got != created {
		t.Fatalf("get = %+v, %v; want %+v", got, err, created)
	}
}

func TestInvalidBriefIsNotStored(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	if _, err := s.Create(ctx, " ", time.Now(), placeholder()); !errors.Is(err, brief.ErrInvalidText) {
		t.Fatalf("got %v", err)
	}
	if list, _ := s.List(ctx, 10); len(list) != 0 {
		t.Fatalf("stored %d briefs", len(list))
	}
}

func TestListNewestFirst(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	for _, text := range []string{"first", "second", "third"} {
		if _, err := s.Create(ctx, text, time.Now(), placeholder()); err != nil {
			t.Fatal(err)
		}
	}
	list, err := s.List(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Text != "third" || list[1].Text != "second" {
		t.Fatalf("list = %+v", list)
	}
}

func TestUnknownBrief(t *testing.T) {
	if _, err := newStore(t).Get(context.Background(), 42); !errors.Is(err, brief.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

// placeholder is a brief's first plan record, as the planning service stores it.
func placeholder() brief.PlanRecord {
	return brief.PlanRecord{ReferenceAt: time.Now(), Status: "error", Model: "none", PromptVersion: "test",
		Result: []byte(`{"status":"error","error":"not planned yet"}`), CreatedAt: time.Now()}
}

func TestConcurrentVersionsAreRefused(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	b, err := s.Create(ctx, "VIP müşteriler", time.Now(), placeholder())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddVersion(ctx, b.ID, 1, "VIP müşteriler (Clarified: a → b)", brief.FromClarification, time.Now(), placeholder()); err != nil {
		t.Fatal(err)
	}
	// A second tab still at version 1:
	if _, err := s.AddVersion(ctx, b.ID, 1, "VIP müşteriler (Clarified: a → c)", brief.FromClarification, time.Now(), placeholder()); !errors.Is(err, brief.ErrStaleVersion) {
		t.Fatalf("got %v, want ErrStaleVersion", err)
	}
}

func TestAnyBriefHasAPlanFromItsCreation(t *testing.T) {
	s := newStore(t)
	ctx := context.Background()
	b, err := s.Create(ctx, "x", time.Now(), placeholder())
	if err != nil {
		t.Fatal(err)
	}
	if p, err := s.LatestPlan(ctx, b.ID); err != nil || p.ID == 0 {
		t.Fatalf("plan %+v, %v", p, err)
	}
}

// D25: the AI budget is counted in the database; the request after the limit is refused.
func TestAIBudgetStopsAtTheDailyLimit(t *testing.T) {
	db := freshDB(t, "brief/init/01-schema.sql")
	ctx := context.Background()
	now := time.Now()
	day := budget.New(db, 2, 50, time.UTC)
	require.NoError(t, day.Spend(ctx, now))
	require.NoError(t, day.Spend(ctx, now))
	var over *budget.ExceededError
	require.ErrorAs(t, day.Spend(ctx, now), &over)
	require.NoError(t, day.Spend(ctx, now.Add(24*time.Hour)), "a new day")
	month := budget.New(db, 9, 3, time.UTC)
	require.ErrorAs(t, month.Spend(ctx, now.Add(48*time.Hour)), &over, "the month's limit")
}
