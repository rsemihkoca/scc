//go:build eval

// Package eval runs the brief cases against the REAL model (costs money; needs ANTHROPIC_API_KEY):
//
//	make eval
//
// Each case says what the planner must do with a brief: ready (and, where known, the exact audience
// on the seeded CRM), clarify, or reject. Every prompt version must pass every case (D13). The
// result table is written to scc-docs/journal/eval-<prompt version>.md.
package eval

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rsemihkoca/scc/scc-backend/brief-service/audience"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/brief"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/crm"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planner"
	"github.com/rsemihkoca/scc/scc-backend/brief-service/planning"
)

type evalCase struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Brief  string `json:"brief"`
	Want   string `json:"want"`
	Total  *int64 `json:"total"` // optional: the exact audience when known
}

type row struct {
	c        evalCase
	got      string
	total    int64
	pass     bool
	detail   string
	duration time.Duration
}

func TestPromptCases(t *testing.T) {
	key, crmURL, adminURL := os.Getenv("ANTHROPIC_API_KEY"), os.Getenv("TEST_CRM_URL"), os.Getenv("TEST_DATABASE_URL")
	if key == "" || crmURL == "" || adminURL == "" {
		t.Skip("needs ANTHROPIC_API_KEY, TEST_CRM_URL and TEST_DATABASE_URL (make eval)")
	}
	raw, err := os.ReadFile("cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []evalCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	crmDB, err := pgxpool.New(ctx, crmURL)
	if err != nil {
		t.Fatal(err)
	}
	briefDB := scratchBriefDB(t, adminURL) // the eval's briefs never mix with the dev database
	var loaded time.Time
	if err := crmDB.QueryRow(ctx, `SELECT loaded_at FROM crm.snapshot`).Scan(&loaded); err != nil {
		t.Fatal(err)
	}
	reader := crm.NewReader(crmDB)
	svc := &planning.Service{
		Briefs: brief.NewStore(briefDB), Planner: planner.Planner{Model: &planner.Recording{Inner: planner.NewClaude(key, "claude-haiku-5-5"), Dir: "/ai-recordings"}},
		Audience: audience.Service{Counter: reader}, Catalog: reader, TenantName: "L'Oréal",
		Location: time.UTC, Clock: func() time.Time { return loaded },
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	rows := make([]row, len(cases))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4) // a few at a time
	for i, c := range cases {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			start := time.Now()
			r := row{c: c}
			v, err := svc.Create(ctx, c.Brief)
			r.duration = time.Since(start)
			if err != nil {
				r.got, r.detail = "error", err.Error()
				rows[i] = r
				return
			}
			o, _ := planning.UnmarshalOutcome(v.Plan.Result)
			r.got = o.Status()
			switch o := o.(type) {
			case planning.Ready:
				r.total = o.Audience.Counts.Total
				r.detail = strings.Join(o.Audience.Conditions, "; ")
			case planning.Clarify:
				var qs []string
				for _, q := range o.Questions {
					qs = append(qs, q.Topic)
				}
				r.detail = "asks: " + strings.Join(qs, ", ")
			case planning.Rejected:
				r.detail = o.Reason
			case planning.Failed:
				r.detail = o.Error
			}
			r.pass = r.got == c.Want && (c.Total == nil || *c.Total == r.total)
			rows[i] = r
		}()
	}
	wg.Wait()

	passed := 0
	var b strings.Builder
	fmt.Fprintf(&b, "# Prompt eval: %s\n\nModel claude-haiku-5-5, CRM as of %s. %s\n\n| case | want | got | audience | pass | what it did |\n|---|---|---|---|---|---|\n",
		planner.PromptVersion, loaded.Format(time.RFC3339), time.Now().UTC().Format(time.RFC3339))
	for _, r := range rows {
		want := r.c.Want
		if r.c.Total != nil {
			want += fmt.Sprintf(" (%d)", *r.c.Total)
		}
		mark := "FAIL"
		if r.pass {
			mark, passed = "pass", passed+1
		} else {
			t.Errorf("%s: want %s, got %s %d: %s", r.c.ID, want, r.got, r.total, r.detail)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %d | %s | %s |\n", r.c.ID, want, r.got, r.total, mark, strings.ReplaceAll(r.detail, "|", "/"))
	}
	fmt.Fprintf(&b, "\n**%d / %d passed.**\n", passed, len(rows))
	os.MkdirAll("/scc-docs-journal", 0o755)
	os.WriteFile("/scc-docs-journal/eval-"+planner.PromptVersion+".md", []byte(b.String()), 0o644)
	t.Logf("%d / %d passed", passed, len(rows))
}

// scratchBriefDB creates a temporary brief database from scc-db/brief/init and drops it at the end.
func scratchBriefDB(t *testing.T, adminURL string) *pgxpool.Pool {
	ctx := context.Background()
	name := fmt.Sprintf("eval_%d", time.Now().UnixNano())
	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close(ctx)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		if c, err := pgx.Connect(ctx, adminURL); err == nil {
			c.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
			c.Close(ctx)
		}
	})
	schema, err := os.ReadFile("/scc-db/brief/init/01-schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, string(schema)); err != nil {
		t.Fatal(err)
	}
	return db
}
