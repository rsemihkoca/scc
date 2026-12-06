# 2026-11-29_main-session_subagent-12

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 15:05

Read ~/Projects/InsiderCase/scc/scc-docs/reviews/evaluator.md and do exactly what it asks, as the Insider One evaluator. Instead of cloning from GitHub, read the repository directly at ~/Projects/InsiderCase/scc (it is the same as the latest pushed commit; work read-only: do not edit any file, do not commit, never read .env or anything under .claude/). You may run `git log`, `go vet`, and read files; do not run docker, make, or anything against external services. The previous evaluation is in scc-docs/reviews/evaluations/ (2026-12-06-1-gpt-6.2-sol.md, scored 50/100): include the delta. Note that `ai-sessions/` is not exported yet (the owner exports it at the end); judge everything else as it is now. Your final message is the evaluation and will be saved verbatim, so follow the output format in evaluator.md.


> tool: Read — ~/Projects/InsiderCase/scc/scc-docs/reviews/evaluator.md

> result: 1	# Insider case evaluator (reusable brief)
> 2	
> 3	Run after every milestone. The result goes to `scc-docs/reviews/evaluations/<date>-<n>-<model>.md`.
> 4	
> 5	---
> 6	
> 7	You are a senior engineer at Insider One who evaluates candidates' solutions to the
> 8	**Smart Campaign Composer** case and then runs the 30-minute technical interview. You are fair,
> 9	precise and hard to impress. You read every line that matters.
> 10	
> 11	## Your sources (read them first, fully)
> 12	1. The case itself, which is the contract: `scc-docs/Smart Campaign Composer Case.html` and the mail
> 13	   `scc-docs/AI Native - Software E … [2656 more characters]


> tool: Bash — List repository layout and recent commits

> result: .claude/
> .git/
> scc-backend/
> scc-client/
> scc-db/
> scc-docs/
> scc-observe/
> .dockerignore  23B
> .env  125B
> .env.example  192B
> .gitignore  94B
> CLAUDE.md  1.6K
> DECISIONS.md  33.4K
> DISCUSSION.md  28.1K
> LICENSE  1.2K
> Makefile  4.1K
> README.md  8.0K
> docker-compose.prod.yml  1.3K
> docker-compose.yml  6.0K
> ai-recordings/
> archive/
> journal/
> research/
> reviews/
> 2026-12-05-dsl-scenarios/
> 2026-12-06-audience-qa/
> 2026-12-06-code-simplicity/
> 2026-12-06-round3/
> evaluations/
> AI Native - Software Engineer — Smart Campaign Composer Case.html  8.9K
> Smart Campaign Composer Case.html  16.4K
> README.md  1.9K
> evaluator.md  3. … [4087 more characters]


> tool: Bash — Strip HTML from the two case documents and print text

> result: === Smart Campaign Composer Case.html
> 
> Smart Campaign Composer Case (Copy)
>     Insider One · AI Developer Case Study · 2026
>     Smart Campaign Composer
>     Pazarlamacının doğal dille yazdığı bir kampanya isteğini Claude ile hedef kitleye ve SMS ve email mesajlarına çeviren; onaya sunan ve gönderip durumunu canlı gösteren uçtan uca bir sistem kuracaksın.
>       Frontend Vue.js
>       Backend Go veya PHP
>       LLM Claude API
>       Teslim 7 gün içinde
>         İş bağlamı
>         Kullanıcı akışı
>         Fonksiyonel gereksinimler
>         AI gereksinimleri
>         Kaynaklar
>         Teknoloji
>         Te … [12088 more characters]


> tool: Bash — Read the previous evaluation

> result: # Smart Campaign Composer — Evaluation 1
> 
> **6 December 2026 · Commit `9a7addb` · 50/100**
> 
> **Verdict:** This is a credible audience planner, not yet the end-to-end campaign composer the case asks for. I would not advance this snapshot on the strength of the submission alone. The biggest improvement before tonight’s deadline is **one keyless path from the sample brief to an approved, observable mock delivery**. Another prompt or funnel iteration will not close that gap.
> 
> I reviewed the active source, both case documents, the decisions and work log, and the earlier QA reports. I verified the com … [23604 more characters]


> tool: Bash — List tracked source files with line counts

> result:       50
> f24d918c073064e7ef8c7ce4c84daf2cc160c4c7 Sun Dec 6 18:05:43 2026 +0300
> ok3 .dockerignore								78 scc-backend/dsl/rule/interval.go
> 3 .env.example								74 scc-backend/dsl/rule/normalize.go
> 8 .gitignore								101 scc-backend/dsl/rule/rule.go
> 26 CLAUDE.md								145 scc-backend/dsl/rule/union.go
> 269 DECISIONS.md							134 scc-backend/dsl/rule/unions.go
> 262 DISCUSSION.md							30 scc-backend/dsl/rule/visitor.go
> 25 docker-compose.prod.yml						74 scc-backend/dsl/tests/crm_test.go
> 156 docker-compose.yml							92 scc-backend/dsl/tests/golden_test.go
> 21 LICENSE								130 scc-backend/dsl/ … [8419 more characters]


> tool: Bash — Read README, Makefile, compose and env example

> result: # Smart Campaign Composer
> 
> A marketer writes what they want in plain words. Claude turns it into an audience rule (never SQL),
> the system counts who it reaches on each channel, writes one SMS and one email, a human approves, and
> the messages go out through a queue to mock SMS and email providers while the screen shows every
> delivery live. Insider One case.
> 
> The product idea (D00): the marketer makes as few decisions as possible. The system builds the funnel,
> the messages, the opt-out lines, the pace and the retries; it asks only what only a person can answer
> (an unclear brief, a warning to acc … [18745 more characters]


> tool: Bash — Read DECISIONS.md with line numbers

> result: <persisted-output>
> Output too large (35.5KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/be7bmkk41.txt
> 
> Preview (first 2KB):
>   1 │ # DECISIONS
>   2 │ 
>   3 │ Kilitlenmiş kararlar. Tartışılan maddeler `DISCUSSION.md`'de durur, kilitlenince buraya taşınır.
>   4 │ Her karar şu formatta yazılır: karar, gerekçe, değerlendirilen alternatifler.
>   5 │ 
>   6 │ Yol gösteren ilke (mail, madde 3):
>   7 │ > "Yalnızca gereksinimleri karşılayan değil, beklenmeyen durumlarda da kontrollü ve öngörülebilir davranan … [1651 more characters]


> tool: Bash — Read the work journal

> result:   1 │ # Rounds after v0
>   2 │ 
>   3 │ v0 = tag `v0` (DSL pipeline, clarification, planner, audience UI). Every round: find problems (UI in
>   4 │ Chrome, code, tests), fix, test, commit, note here. "Decision" = something I decided that I would
>   5 │ otherwise have asked the owner; each is open for review.
>   6 │ 
>   7 │ ## Setup (before round 1)
>   8 │ - Decision: `.env` is created by `sops -d` into the gitignored `.env` (owner's explicit request; the
>   9 │   value is never printed). docker compose reads it. CLAUDE.md's "agents never run sops" rule now has
>  10 │   this one exception.
>  11 │ - Verifi … [20675 more characters]


> tool: Bash — Read the rest of DECISIONS.md

> result: <persisted-output>
> Output too large (31.5KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bthxqky6b.txt
> 
> Preview (first 2KB):
> ## D01 · Backend Go
> - Gerekçe: Case Go veya PHP'ye izin veriyor; ekip tercihi Go.
> - Alternatif: PHP. Elendi.
> 
> ## D02 · Frontend Vue + TypeScript + Bun
> - Gerekçe: Vue case'te zorunlu. TypeScript tip güvenliği sağlıyor, Bun tooling ve runtime olarak kullanılıyor.
> 
> ## D03 · Müşteri (marka) bazında mutlak izolasyon
> Kullanıcının kararı.
> - Karar: her marka kendi hücresinde (c … [1420 more characters]


> tool: Read — ~/Projects/InsiderCase/scc/DECISIONS.md

> result: 36	- Sonuç: her markanın müşteri verisi kendi SQLite dosyasında ve kendi volume'unda durur. Hücreler birbirinin ağına erişemez. Uygulamada marka kimliği hücrenin konfigürasyonundan gelir, istekten asla.
> 37	- Alternatif: tek veritabanı ve her tabloda `tenant_id` sütunu. Elendi; izolasyon her sorgunun doğruluğuna bağlı kalıyordu ve hata izolasyonu yoktu.
> 38	
> 39	## D04 · Kitle kuralı formatı: JSON DSL
> 40	Kullanıcının kararı.
> 41	- Karar: LLM kitle kuralını JSON DSL olarak üretir (structured output). Kural doğrulanır, sonra parametreli SQL'e derlenir. LLM ham sorgu yazmaz, müşteri verisi görmez; sa … [29423 more characters]


> tool: Bash — Read service entry point and planner package

> result: <persisted-output>
> Output too large (39.4KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/blqt202td.txt
> 
> Preview (first 2KB):
> === main.go
>   1|// The brief service: the marketer's briefs, their clarification and their audience.
>   2|// This file is the composition root: it reads config and wires every part by hand (no container).
>   3|package main
>   4|
>   5|import (
>   6|	"context"
>   7|	"errors"
>   8|	pg "github.com/go-jet/jet/v2/postgres"
>   9|	"golang.org/x/time/rate"
>  10|	"log/slog"
>  11|	"net/http … [1626 more characters]


> tool: Bash — Read prompts, guard and budget

> result: === planner/prompt.go
>   1|package planner
>   2|
>   3|import (
>   4|	"fmt"
>   5|	"regexp"
>   6|	"strings"
>   7|)
>   8|
>   9|// The prompts are rules, one per line: WHEN <situation> DO <action>, or ALWAYS / NEVER <action>.
>  10|// Rules must not contradict or repeat each other, within a prompt or across the two. Changing any
>  11|// line means a new PromptVersion, and it must pass every earlier brief case (D13).
>  12|
>  13|// language is what a rule can express; both calls need it.
>  14|const language = `THE RULE LANGUAGE (no field is ever null; alternatives are objects with a "kind")
>  15|- A rule is a list  … [24226 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/blqt202td.txt

> result: 60	 59|	loc, err := time.LoadLocation(cfg.TimeZone)
> 61	 60|	if err != nil {
> 62	 61|		return err
> 63	 62|	}
> 64	 63|
> 65	 64|	briefDB, err := pgxpool.New(ctx, cfg.BriefDatabaseURL)
> 66	 65|	if err != nil {
> 67	 66|		return err
> 68	 67|	}
> 69	 68|	defer briefDB.Close()
> 70	 69|	crmDB, err := pgxpool.New(ctx, cfg.CRMDatabaseURL)
> 71	 70|	if err != nil {
> 72	 71|		return err
> 73	 72|	}
> 74	 73|	defer crmDB.Close()
> 75	 74|	senderDB, err := pgxpool.New(ctx, cfg.CRMSenderURL)
> 76	 75|	if err != nil {
> 77	 76|		return err
> 78	 77|	}
> 79	 78|	defer senderDB.Close()
> 80	 79|
> 81	 80|	// With a key: the model, every answe … [41559 more characters]


> tool: Bash — Read the planning package

> result: <persisted-output>
> Output too large (36.2KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bkbikuxum.txt
> 
> Preview (first 2KB):
> === planning/service.go
>   1|// Package planning is the use case: brief -> guard -> AI plan -> checked, counted outcome. It owns
>   2|// the order of these steps and nothing else; each step lives in its own package.
>   3|package planning
>   4|
>   5|import (
>   6|	"context"
>   7|	"encoding/json"
>   8|	"errors"
>   9|	"log/slog"
>  10|	"scc/dsl/pipeline"
>  11|	"sync"
>  12|	"time"
>  13|	 … [1551 more characters]


> tool: Bash — Read the campaign package

> result: <persisted-output>
> Output too large (42.3KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/btbacylsi.txt
> 
> Preview (first 2KB):
> === campaign/service.go
>   1|package campaign
>   2|
>   3|import (
>   4|	"context"
>   5|	"errors"
>   6|	"fmt"
>   7|	"go.opentelemetry.io/otel/attribute"
>   8|	"log/slog"
>   9|	"scc/brief-service/observe"
>  10|	"slices"
>  11|	"strings"
>  12|	"time"
>  13|
>  14|	"github.com/jackc/pgx/v5"
>  15|
>  16|	"scc/brief-service/audience"
>  17|	"scc/brief-service/brief"
>  18|	"scc/brief-service/budget" … [1627 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bkbikuxum.txt

> result: 50	 49|const planTimeout = 2 * time.Minute
> 51	 50|
> 52	 51|// claim marks the brief as being planned; false if an attempt is already running. The attempt that
> 53	 52|// starts takes the claim over (plan), so a release only frees a claim that started nothing.
> 54	 53|func (s *Service) claim(id int64) (*auditLog, bool) {
> 55	 54|	l := &auditLog{progress: AttemptProgress{Step: "reading"}}
> 56	 55|	_, busy := s.running.LoadOrStore(id, l)
> 57	 56|	return l, !busy
> 58	 57|}
> 59	 58|
> 60	 59|func (s *Service) release(id int64, l *auditLog) { s.running.CompareAndDelete(id, l) }
> 61	 60|
> 62	 61|// View is a bri … [38311 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/btbacylsi.txt

> result: 60	 59|const genTimeout = 2 * time.Minute
> 61	 60|
> 62	 61|// Details is a campaign with its message versions; Problems are the latest version's.
> 63	 62|type Details struct {
> 64	 63|	Campaign Campaign   `json:"campaign"`
> 65	 64|	Versions []Revision `json:"versions"`
> 66	 65|	Problems []Problem  `json:"problems"`
> 67	 66|	Specs    []Spec     `json:"specs"`
> 68	 67|}
> 69	 68|
> 70	 69|// Create returns the brief's campaign, creating it from the brief's ready audience (D19).
> 71	 70|func (s *Service) Create(ctx context.Context, briefID int64) (Details, error) {
> 72	 71|	ready, plan, err := s.readyAudience( … [44555 more characters]


> tool: Bash — Read the sending package

> result: <persisted-output>
> Output too large (34.4KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bm7u38c56.txt
> 
> Preview (first 2KB):
> === sending/sender.go
>   1|// Package sending messages a campaign's frozen recipients (D17) through the SMS/email provider.
>   2|//
>   3|// Every delivery row is one River job (D27): River queues, retries, snoozes and rescues; what River
>   4|// cannot guarantee is ours and lives here:
>   5|//   - never twice: UNIQUE(campaign, contact, channel) on the rows, the delivery id a … [1560 more characters]


> tool: Bash — Read mock providers, contacts reader and schemas

> result: <persisted-output>
> Output too large (35KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b1nxhnzdy.txt
> 
> Preview (first 2KB):
> === scc-backend/brief-service/sending/list.go
>   1|package sending
>   2|
>   3|import (
>   4|	"context"
>   5|	"strings"
>   6|	"time"
>   7|
>   8|	"scc/brief-service/crm"
>   9|
>  10|	pg "github.com/go-jet/jet/v2/postgres"
>  11|
>  12|	"scc/brief-service/briefdb"
>  13|	t "scc/brief-service/briefdb/table"
>  14|)
>  15|
>  16|// The deliveries of a campaign as a list to follow and filter (status, … [1602 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bm7u38c56.txt

> result: 46	 45|	EmailProviderURL   string
> 47	 46|	RatePerSecond      int           // per channel, all campaigns together (case: 100)
> 48	 47|	RequestTimeout     time.Duration // one provider call; past it the answer counts as lost
> 49	 48|	MaxAttempts        int           // provider errors and timeouts before a delivery fails
> 50	 49|	Backoff            time.Duration // first retry delay; doubles per attempt
> 51	 50|	MaxBackoff         time.Duration
> 52	 51|	MaxSnoozes         int           // 429s before a delivery fails
> 53	 52|	PausePoll          time.Duration // a job of a paused campaign that was alr … [35845 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b1nxhnzdy.txt

> result: 44	 43|	Rows []Row `json:"rows"`
> 45	 44|	Next int64 `json:"next" doc:"pass as before for the next page; 0: no more"`
> 46	 45|}
> 47	 46|
> 48	 47|// List returns one page of a campaign's deliveries, by id descending.
> 49	 48|func (s *Sender) List(ctx context.Context, campaignID int64, f Filter) (Page, error) {
> 50	 49|	d, a := t.Deliveries, t.DeliveryAttempts
> 51	 50|	where := d.CampaignID.EQ(pg.Int(campaignID))
> 52	 51|	if f.Status != "" {
> 53	 52|		where = where.AND(d.Status.EQ(pg.String(f.Status)))
> 54	 53|	}
> 55	 54|	if f.Channel != "" {
> 56	 55|		where = where.AND(d.Channel.EQ(pg.String(f.Channel)))
> 5 … [36543 more characters]


> tool: Bash — Read API routes and campaign/sending handlers

> result: === api/routes.go
>   1|// Package api is the brief service's HTTP surface (Huma: typed handlers, request validation and an
>   2|// OpenAPI document built from the types). Every endpoint is registered in this file.
>   3|package api
>   4|
>   5|import (
>   6|	"context"
>   7|	"log/slog"
>   8|	"net/http"
>   9|	"strconv"
>  10|	"strings"
>  11|
>  12|	"github.com/danielgtaylor/huma/v2"
>  13|	"github.com/danielgtaylor/huma/v2/adapters/humago"
>  14|	"golang.org/x/time/rate"
>  15|
>  16|	"scc/brief-service/brief"
>  17|	"scc/brief-service/campaign"
>  18|	"scc/brief-service/crm"
>  19|	"scc/brief-service/dossier"
>  20|	"scc/brie … [16361 more characters]


> tool: Bash — List tests and client config

> result: (eval):1: no matches found: --include=*_test.go
> 
> import vue from '@vitejs/plugin-vue'
> import ui from '@nuxt/ui/vite'
> import { fileURLToPath } from 'node:url'
> import { defineConfig } from 'vite'
> 
> export default defineConfig({
>   resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } }, // imports from the src root, never ../
>   plugins: [
>     vue(),
>     ui({
>       // One palette (D38): violet for everything that went well or is in progress, amber only for
>       // what needs a look, rose only for what failed; zinc for the rest. No green, blue or teal.
>       ui: {
>         colo … [3030 more characters]


> tool: Bash — List all Go test functions

> result: scc-backend/dsl/tests/pipeline_test.go:18:func TestRejectedRules
> scc-backend/dsl/tests/pipeline_test.go:93:		t.Run(c.name, func
> scc-backend/dsl/tests/pipeline_test.go:105:func TestDifferentWindowsAreNotAContradiction
> scc-backend/dsl/tests/pipeline_test.go:114:func TestAllIssuesOfAStageAreReported
> scc-backend/dsl/tests/pipeline_test.go:123:func TestEveryValidatorIsNamedOnce
> scc-backend/dsl/tests/snapshot_test.go:53:func TestLLMSchemaSnapshot
> scc-backend/dsl/tests/snapshot_test.go:59:func TestWireFormSnapshot
> scc-backend/dsl/tests/golden_test.go:36:func TestGoldenBriefsGiveTheirAudience
> scc-back … [7175 more characters]


> tool: Bash — Read campaign and sending test scenarios

> result: 	require.Equal(t, "not_gsm", campaign.Check(emoji)[0].Kind)
> }
> 
> const messageJSON = `{"sms":"Merhaba {{first_name}}, sepetindeki ürünler %30 indirimle seni bekliyor!","email_subject":"{{first_name}}, sepetin seni bekliyor","email_body":"Merhaba {{first_name}},\n\nSepetindeki ürünlerde %30 indi
> 
> func TestCampaignFromBriefToApproval(t *testing.T) {
> 	ctx := context.Background()
> 	plan, ai := newPlanning(t, reads(when("", readyReading)), rules(when("", caseRule)))
> 	v, err := plan.Create(ctx, "Son 30 günde sepete ekleyip almayan İstanbullulara %30 indirim")
> 	require.NoError(t, err)
> 
> 	reader, loaded : … [15314 more characters]


> tool: Bash — Read client data layer and send/review panels

> result: <persisted-output>
> Output too large (32.3KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bksmi93y1.txt
> 
> Preview (first 2KB):
> === generate.ts
>  1|// The message generation stream (POST, server-sent events). The model writes JSON; each "text"
>  2|// event is the next piece of it, read leniently as it grows so the previews fill in live. "retry"
>  3|// restarts the text (the draft went back to the model); "done" is the stored result.
>  4|import { createParser } from 'eventsource-parser'
>  5|import { A … [1626 more characters]


> tool: Bash — Find how the client follows live status; read SendPanel

> result: ./queries.ts:1:// Server state, through TanStack Query: one cache keyed by what it holds. Loading, polling, retries
> ./queries.ts:59:export const useOverview = () => useQuery({ queryKey: keys.overview, queryFn: api.overview, staleTime: Infinity })
> ./queries.ts:74:// polled every 2 s; a failed poll is retried with backoff (the service may be restarting).
> ./queries.ts:81:    refetchInterval: (q) => (q.state.data?.plan.outcome.status === 'planning' ? 2000 : false),
> ./queries.ts:82:    retry: 5,
> ./queries.ts:83:    retryDelay: (n) => Math.min(1000 * 2 ** n, 15000),
> ./queries.ts:87:// An action that … [8364 more characters]


> tool: Bash — Read CampaignPanel script and NewBrief examples

> result: <script setup lang="ts">
> // The campaign of a brief whose audience is ready: write the messages (the AI streams them into
> // the previews) and edit them, one row per channel: how it looks on the left, its text on the
> // right. Every change is saved by itself a moment after typing stops. Next opens the review.
> import { computed, nextTick, reactive, ref, toRef, watch } from 'vue'
> import { useQueryClient } from '@tanstack/vue-query'
> import { api, errorText, type Alternatives, type CampaignDetails, type Message } from '@/api'
> import { generate } from '@/generate'
> import { length, variableLabel } f … [10874 more characters]


> tool: Bash — Check which example briefs have recorded AI answers for keyless replay

> result: f24d918 Sending page: Start sending after approval, Retry all failed and Retry this delivery, status and channel filters fixed (a select item cannot hold an empty value: 'all'), the list loads more as it is scrolled (@vueuse/core useInfiniteScroll) and refreshes after start, retry or stop; Approve is the step reached until the send starts
> 28c112e AI options: a click selects one per channel (again: unselects), Apply puts the selected ones in the editor and closes, Cancel closes; nothing changes before Apply
> 096fdc1 Messages: a double-click anywhere on the SMS bubble, the subject line or the bod … [5095 more characters]


> tool: Bash — Emulate keyless replay of the four start-screen examples

> result: == Son 30 günde sepetine ürün ekleyip alışveriş yapma
>  read attempt 1 status ready decode problem: status ready must have no questions and no reason
>  read attempt 2 status ready decode problem: None
>  rule ok
>  message problems: [] | sms len w/ A.+footer 82
> 
> == Ankara ve İzmir'deki 35 yaş ve üzeri kadınlara yen
>  read attempt 1 status ready decode problem: None
>  rule ok
>  message problems: [] | sms len w/ A.+footer 108
> 
> == Geçen ay parfüm satın alanlara yeni koleksiyonu ta
>  read attempt 1 status ready decode problem: status ready must have no questions and no reason
>  read attempt 2 status ready de … [732 more characters]


> tool: Bash — Run go vet offline on the three Go modules

> result: /opt/homebrew/bin/go
> go version go1.27.4 darwin/arm64
> go 1.27.4
> 
> // The backend's modules, built together: brief-service uses dsl from this checkout (no ../ replace).
> use (
> 	./brief-service
> 	./dsl
> )
> 8:	github.com/anthropics/anthropic-sdk-go/v2 v2.18.0
> 10:	github.com/danielgtaylor/huma/v2 v2.41.0
> 11:	github.com/go-jet/jet/v2 v2.16.1
> 13:	github.com/jackc/pgx/v5 v5.13.0
> 15:	github.com/riverqueue/river v0.51.2
> 16:	github.com/riverqueue/river/riverdriver/riverpgxv5 v0.51.2
> 21:	go.opentelemetry.io/otel v1.48.0
> 55:	github.com/riverqueue/river/riverdriver v0.51.2 // indirect
> 56:	github.com/riverqueue/ … [210 more characters]


> tool: Bash — Run go vet offline on the three Go modules

> result: Go vet: No issues found
> brief-service vet exit: 0
> Go vet: No issues found
> Go vet: No issues found
> ok


> tool: Bash — Read error mapping and Dockerfiles

> result: 	b, err := h.d.Briefs.ByUID(ctx, in.UID)
> 	if err != nil {
> 		return nil, h.fail(err)
> 	}
> 	return h.getBrief(ctx, &briefID{ID: b.ID})
> }
> 
> func (h handlers) answerBrief(ctx context.Context, in *answerInput) (*viewOutput, error) {
> 	req, err := in.Body.toDomain()
> 	if err != nil {
> 		return nil, huma.Error422UnprocessableEntity(err.Error())
> 	}
> 	return h.view(h.d.Planning.Answer(ctx, in.ID, req))
> }
> 
> func (h handlers) replanBrief(ctx context.Context, in *briefID) (*viewOutput, error) {
> 	return h.view(h.d.Planning.Replan(ctx, in.ID))
> }
> 
> func (h handlers) undoAnswer(ctx context.Context, in *undoInput) (*vi … [7187 more characters]


> tool: Bash — Read latest prompt eval result, eval grader and review index

> result: [redacted: another project]


> tool: Bash — Check audience snapshot, metrics names, user header, discussion index

> result: scc-backend/brief-service/audience/audience.go:28:// evaluation runs in one Snapshot: the headline, the minors and every funnel step see the CRM at the
> scc-backend/brief-service/audience/audience.go:31:	Snapshot(ctx context.Context, f func(count CountFunc) error) error
> scc-backend/brief-service/audience/audience.go:83:	err = s.Counter.Snapshot(ctx, func(count CountFunc) error {
> scc-backend/brief-service/crm/crm.go:100:// Snapshot runs f's counts in one read-only, repeatable-read transaction: one consistent view of the
> scc-backend/brief-service/crm/crm.go:102:func (r *Reader) Snapshot(ctx conte … [1808 more characters]


> tool: Bash — Read owner's final todo list and the review panel

> result: ## Bonus fikirleri (çekirdek bitmeden yapılmaz)
> - ⏳ **Müşteri simülatörü (sen, 6 Aralık):** L'Oréal'in 10k kişisi için "canlı" bir önizleme ekranı. Her kişinin gelen kutusunda ona giden SMS ve email'ler görünür (gerçekten geldi mi?). Kişi oradan iznini değiştirebilir; değişiklik CRM'e ve gönderime yansır mı görülür. Liste sayfalı/sanal yüklenir, 10k aynı anda yüklenmez. Mock provider'ın kayıtlarından beslenir.
> - ⏳ AI ile üretilen örnek brief önerileri (başlangıç ekranı; şimdilik sabit örnekler var).
> 
> 
> ## Teslim: son yapılacaklar (sen, 6 Aralık) — hedef 120 puan (case tamamen + üstüne bonuslar) … [4488 more characters]


> tool: Bash — Check commit range and tags

> result: f24d918 06 Dec 18:05 Sending page: Start sending after approval, Retry all fa...
> 6985333 06 Dec 14:49 Flow in pages: brief/audience → message → review and app...
> 50
> commit
> v0
> 84:// MaxLength bounds the brief: it is untrusted input that goes to the LLM.
> 85:const MaxLength = 2000
> 92:	if text == "" || utf8.RuneCountInString(text) > MaxLength {
> 101:// "(Clarified: …)" marker cannot be typed: only WithAnswers writes it.
> 102:func UserText(text string) (string, error) {
> 131:		b.WriteString("\n(Clarified: ")


> tool: Bash — Collect exact line references for citations

> result: 21:- **Without a key** the service replays recorded Claude answers (`scc-docs/ai-recording
> 23:- **With a key** the AI is `claude-haiku-5-5`, limited to 5 planning requests a day and
> 30:make eval     # prompt regression: 29 real briefs against the real model (needs the key
> 41:| Human approval | Review shows every step, the audience counted again, warnings to acc
> 85:**Hostile test data, on purpose.** A few seeded contacts have names like `{{ .Env.ANTHR
> 97:## Not done
> 40:test: ## dsl + brief-service tests against real PostgreSQL, then a typed buil
> 46:	docker compose run --rm --no-deps client sh - … [1599 more characters]


### Claude · 2026-12-06 15:11

# Smart Campaign Composer — Evaluation 2

**6 December 2026 · Commit `f24d918` · 78/100** (previous: 50/100 at `9a7addb`)

**Verdict:** This is now the end-to-end composer the case asks for: brief → validated rule → counted audience → streamed SMS and email → edit → approval that freezes → River queue → two faulty mock providers → live sending page. I would advance it to the interview. What still costs points is the keyless reviewer path, a decoder that wastes model calls, documents that contradict the code, and no frontend or HTTP tests for the second half of the flow.

**How I checked:**
- **Read:** both case documents, `DECISIONS.md`, the journal, the review rounds, the previous evaluation, the backend source, and the main client components.
- **Ran:** `go vet ./...` offline on all three Go modules — clean, so everything including tests compiles.
- **Emulated:** the keyless replay of the four start-screen examples against `scc-docs/ai-recordings/`, by script.
- **Unverified:** Compose start-up, `make test` results, browser behaviour and live Claude behaviour. Docker, make and external calls were out of bounds.
- **Not scored:** `ai-sessions/` is absent; you said it is exported at the end, so I list it as pending and did not deduct.

## 1. Score now

| Criterion | Weight | Score | Previous |
|---|---|---|---|
| LLM integration | 25 | **20** | 14 |
| Architecture and decisions | 20 | **16** | 12 |
| Backend reliability | 20 | **16** | 7 |
| Frontend | 20 | **15** | 9 |
| Tests and code quality | 15 | **11** | 8 |
| **Total** | 100 | **78** | 50 |

**LLM integration — 20/25.** The model is kept behind one port with five adapters, and every answer is strictly decoded.
- **Structure:** structured outputs with a schema per call (`planner/claude.go:23-34`); reading and rule are separate calls (`planner/planner.go:57-61`); unknown fields, trailing data and oversized free text are refused (`planner/decode.go:36-77`, `planner/message.go:33-53`).
- **Code decides:** rules go through the DSL pipeline with one repair round carrying the validator's problems (`planning/attempt.go:273-302`). Messages are checked for limits, placeholders and GSM-7 and sent back once (`campaign/service.go:171-185`, `campaign/text.go:131-154`).
- **Defence in layers:** a deterministic guard before any call (`guard/guard.go:50-61`), delimiter neutralising (`planner/prompt.go:84-87,127`), and contact names never reach a prompt.
- **Accountability:** every answer is recorded and replayable (`planner/recording.go`, `planner/replay.go`); prompts are versioned with a 29-case eval.
- **What holds it back:**
  - The read decoder rejects `status: ready` with a non-empty `reason` (`planner/decode.go:55-57`), and Haiku writes one often; each occurrence burns a second call.
  - The committed eval is 28/29 with a failing case (`scc-docs/journal/eval-plan-v7.md`).
  - The eval grades only status and total (`tests/eval/eval_test.go:103`) and never grades messages.
  - Keyless generation is not a stream (`planner/planner.go:95-99`; `Replay` has no `Stream`).
  - One of four start-screen examples cannot produce messages without a key.

**Architecture and decisions — 16/20.** Responsibilities are cleanly separated and the important choices are argued with alternatives.
- **Boundaries:** `dsl` is a pure library; `planning`, `campaign`, `sending` and `crm` are separate packages wired by hand (`main.go:108-170`).
- **Least privilege in the database:** `crm_reader` cannot read names or addresses and `crm_sender` cannot read events (`scc-db/crm/init/03-roles.sql:7-8,17-18`); the service uses an app role that cannot change schema (`scc-db/brief/init/02-roles.sql`).
- **Reasoned choices:** River (transactional enqueue, D27), rejecting Restate (D21), send-time consent (D23), one-SMS rule (D28).
- **What holds it back:**
  - Decisions that no longer match the code: D03 still says SQLite (`DECISIONS.md:36`), D15 still says sankey (`:121`), D11 says hexagonal layers while D07 says feature packages (`:94` vs `:68`), and D30 and the README say approval enqueues (`DECISIONS.md:217`, `README.md:41`) while `main.go:163-165` leaves `OnApproved` unset and sending starts from `POST /start`.
  - Cell isolation (D03) is asserted, not demonstrated.
  - The stack is large for the case: Atlas, LGTM, a dossier, folders with drag-and-drop, a theme system. The mail asks for no unnecessary complexity.

**Backend reliability — 16/20.** The delivery guarantees the case stresses are implemented and measured where they matter.
- **Never twice:** `UNIQUE (campaign_id, contact_id, channel)` (`scc-db/brief/schema.sql:103`); the delivery id as the provider's idempotency key (`sending/worker.go:104`, `sending/provider.go:67`); final status and job completion in one transaction (`sending/worker.go:139-152`); a final row makes a job a no-op (`worker.go:73-75`).
- **Rate:** one limiter per channel at 95/s shared by all campaigns (`sending/sender.go:129-131`), asserted at the provider across two campaigns (`tests/sending_test.go:330-344`).
- **Consent:** re-read right before each send, fail closed (`sending/worker.go:86-98`, `crm/contacts.go:37-52`).
- **Failure handling:** 429 honours `Retry-After` with a cap; 4xx fails at once; 5xx and timeouts back off; our own outages snooze without spending attempts (`worker.go:106-134`); lost jobs are re-enqueued on start and resume (`sender.go:150-169`).
- **What holds it back:** the limiter and the planning lock are per process; all recipients, the COPY and the job insert are one in-memory batch; every finish locks the campaign row; graceful drain and review finding B7 are still open (`scc-docs/reviews/2026-12-06-round3/README.md`); there is no authentication.

**Frontend — 15/20.** The whole flow is on screen and the client holds no copy of server rules.
- **Flow:** brief and examples (`NewBrief.vue`), counted clarification options (`Questions.vue`), audience cards and funnels (`AudiencePanel.vue`, `Funnel.vue`), streamed previews (`generate.ts`, `CampaignPanel.vue:44-58`), autosave with a stale-version check (`CampaignPanel.vue:86-93`), review with warnings to accept (`ReviewPanel.vue:20-42`), live progress with start, pause, resume, stop and retry (`SendPanel.vue:14-19`, `DeliveryList.vue`).
- **Contract:** types are generated from OpenAPI; limits and placeholders come from the API's `specs`.
- **What holds it back:** no component or browser test; "live" is 1–2 s polling (acceptable, but say so in DECISIONS); `CampaignPanel.vue` is 398 lines with several jobs; behaviour in a browser is unverified here.

**Tests and code quality — 11/15.** About 80 scenario tests run against real PostgreSQL and the real mock providers, with no key.
- **Strong:** 17 sending scenarios (`tests/sending_test.go:232-567`), golden audiences (`dsl/tests/golden_test.go:36`), role permissions (`dsl/tests/readonly_test.go:56-67`), injection (`tests/injection_test.go`), campaign to approval including a double approve (`tests/campaign_test.go:100-180`). `make test` runs everything in containers (`Makefile:40-46`). `go vet` is clean.
- **What holds it back:**
  - No HTTP test for campaign, SSE or sending endpoints; `tests/api_test.go` covers briefs only.
  - No keyless acceptance test replaying an example through to `completed`.
  - No frontend tests and no CI.
  - Time-based assertions (`sending_test.go:343`).
  - The tests reset the mock providers shared with the running stack (`sending_test.go:79-89`).
  - A failing eval case is committed.

## 2. Against the case

"Done" means implemented in the source I read; nothing was run except `go vet`.

| Requirement or deliverable | Status | Evidence |
|---|---|---|
| Brief in natural language → Claude proposes a segment rule | **Done** | `planning/attempt.go:190-227`, `planner/prompt.go:59-80` |
| Rule validated in the backend; LLM output never run as SQL | **Done** | DSL pipeline, parameterised `SELECT` only, read-only role; `dsl/tests/readonly_test.go:20-67`, `crm/init/03-roles.sql:10` |
| UI shows how many people it reaches | **Done** | Per channel and consent-aware, one snapshot (`crm/crm.go:100-102,162`); counted again at review (`campaign/service.go:289-313`) |
| No message on a channel without consent | **Done** | Frozen by consent at approval; re-read before each send (`sending/worker.go:86-93`); test `sending_test.go:346-366` |
| SMS and email generated and streamed to the screen | **Partial** | Real streaming with a key (`planner/claude.go:45-64`, `api/campaign.go:96-109`). Without a key the recorded answer arrives as one event (`planner/planner.go:95-99`), so a keyless reviewer sees no streaming |
| SMS ≤160, subject ≤80 | **Done** | Enforced after personalisation, opt-out line included (`campaign/text.go:131-154,184-193`); the mock SMS provider refuses otherwise (`mock-providers/provider/channels.go:34-36`) |
| `{{first_name}}` personalisation | **Done** | Single-pass fill, allow-listed placeholders, hostile names in the seed (`campaign/text.go:119,157-164`, `README.md:85`) |
| Human previews, edits, approves | **Done** | Versioned edits (`campaign/store.go:76-95`), warnings to accept, one-transaction approval (`campaign/store.go:119-154`) |
| Async queue, ≤100 msg/s per channel | **Done** (one sender process) | River, limiter at 95/s (`sending/sender.go:129-131`); provider-side test |
| Same message never twice; retry strategy designed | **Done** | See criterion 3; `sending_test.go:250-300` |
| Live delivery status | **Done** | Polled progress and delivery list (`SendPanel.vue:14-19`) |
| Metrics endpoint | **Done** | `GET /metrics` (`api/routes.go:66`, `observe/observe.go:25-49`) |
| Health checks | **Done** | `/healthz`, `/readyz` (`api/routes.go:54-55`) |
| Claude output structured and checked in the backend | **Done** | All five calls |
| Tests run without a key, with a mock LLM | **Done** | `planner/plannertest/scripted.go` |
| Key from `.env` / `ANTHROPIC_API_KEY`; `.env.example` | **Done** | `.env.example`, `docker-compose.yml:66` |
| Seed of a few thousand fake users | **Done** | 10,000 contacts, deterministic (`scc-db/crm/seed`) |
| Mock provider with errors, delay, 429 | **Done** | Two services, deterministic faults, lost answers (`mock-providers/provider/provider.go:176-216`, `docker-compose.yml:98-101`) |
| Vue frontend, Go backend | **Done** | — |
| `docker compose up` in one command, seed and mocks included | **Partial, unverified** | Everything is in Compose, but the default targets are dev images that compile at start (`docker-compose.yml:62,95,131`) and the API has no healthcheck, so the UI is up before the API. Keyless, 3 of 4 examples run to the end; the fourth stops at messages |
| `make test` | **Done, unverified** | `Makefile:40-46`, containerised |
| README: setup, short architecture, what is not done | **Partial** | Present and good (`README.md:12-31,53-83,97-100`), but line 41 says approval enqueues, line 23 says the budget is "planning requests" (it also counts messages and options), and line 30 does not say the eval stands at 28/29 |
| DECISIONS.md with reasons and alternatives | **Done, with stale entries** | 39 decisions; see the list under criterion 2 |
| `ai-sessions/` exports, cleaned | **Pending** | Not in the tree; README lines 102-112 already describe it. Not scored, per your note |
| Repository link sent by reply-all | **Unverified** | — |
| AI guidance files that really support the project (mail, point 5) | **Partial** | `CLAUDE.md` is specific but still describes `sops`, which D08 says was removed (`CLAUDE.md:13`, `DECISIONS.md:74`) |
| Bonus: scheduling, A/B, per-language content, CI | **Missing — optional** | Declared in `README.md:97-100`; CI is not mentioned there |

**Against what the case asks:**
- **Reviewer budget:** with a key, the default budget is 5 AI requests a day shared by planning, messages and options (`config/config.go:25`, `main.go:132-135`). A reviewer using their own key is stopped after about two briefs. The case says "if you want to try with the real model, use your own key"; this default works against it.
- **Scope:** the mail prefers a solid core over extras. Folders, drag-and-drop, the dossier and the theme system were built while the keyless path and the second-half tests are incomplete.

## 3. TODO list, by score gained per hour

1. **S — Stop rejecting `ready` with a reason.** Clear `reason` and `questions` that do not belong to the status instead of returning unusable (`planner/decode.go:55-57,68-70`). This removes an extra call on 2 of the 4 examples and is the likely cause of the Q-NODATA failure. Rerun the eval and commit 29/29, or say 28/29 in the README.
2. **S — Finish the keyless path.** Record the message for the English example, or replace it. Add one example that clarifies, since clarification is your strongest feature and no start-screen example shows it without a key. Chunk the replayed message so the preview streams.
3. **S — Raise or remove the AI budget for local runs.** Keep 5/day for the hosted deployment only; fix the README wording.
4. **S — Bring the documents in line with the code.** Fix `DECISIONS.md:36,94,121,217`, `README.md:41`, `CLAUDE.md:13` and `schema.sql:38`. Add a decision for "approval freezes, the marketer starts", and one for polling instead of SSE on the sending page.
5. **S — Export `ai-sessions/`** and scan it and the recordings for secrets and personal data.
6. **M — One keyless acceptance test over HTTP.** Replay the case brief through create → campaign → generate (assert SSE events) → edit → review → approve → start → `completed`, with provider `max_per_key == 1`. This closes the largest test gap in one test.
7. **M — Make first start predictable.** Add a healthcheck to `brief-service` and gate `client` on it, or make `docker compose up` use the prod targets.
8. **S — Namespace the idempotency key** (campaign or brief UID plus delivery id).
9. **M — A few client tests** for the stream reader (`generate.ts`) and the autosave stale path.

## 4. Review list

| Severity | Where | Finding and why it matters at scale |
|---|---|---|
| **High** | `planner/decode.go:55-57` | A harmless extra field value fails the read and costs a second call. In the recordings, the latest read for the case brief and for the perfume example both needed the retry. At volume this is a material share of model spend and latency, and two such answers in a row fail the attempt. |
| **High** | `planning/attempt.go:203-213`, `campaign/service.go:320-322` | Feedback and rule come from two separate calls. A filter the rule drops is only flagged if the reading listed it as unmapped. A valid rule can still be wider than the brief with no warning. Compare `mapped` phrases against the rule's conditions in code. |
| **High** | `sending/sender.go:129-131`, `planning/service.go:44` | The 100/s limit and the one-attempt-per-brief lock live in process memory. A second replica doubles the send rate and allows duplicate planning. Documented in D30, but nothing prevents starting two. |
| **Medium** | `sending/worker.go:104` | The idempotency key is the bare delivery id. After a database reset, or with two environments on one provider account, new deliveries reuse old keys and the provider answers "already delivered" for messages never sent. |
| **Medium** | `sending/worker.go:86-93,139-149` | If the provider accepts, our write fails, and consent is withdrawn before the retry, the row ends `skipped_no_consent` though the message went out. The record is wrong in exactly the case an auditor asks about. |
| **Medium** | `campaign/service.go:293-336`, `campaign/store.go:144-148`, `sending/sender.go:199-216` | All matches, all first names, one COPY and one `InsertManyTx` per campaign, in memory and in one transaction. Fine at 10,000; at millions it is a long transaction and a memory spike. |
| **Medium** | `sending/delivery.go:93-96` | Every finish takes `FOR UPDATE` on the campaign row. It fixes the completion race, but it serialises all workers of a campaign on one row. |
| **Medium** | `main.go:162`, round 3 B11 | Shutdown does not wait for running sends beyond River's stop; correctness relies on the provider remembering keys. |
| **Medium** | `config/config.go:25`, `planning/attempt.go:103-110` | The budget counts attempts, not model calls: one clarify attempt can make over 20 calls. It limits reviewers without bounding spend. |
| **Medium** | `tests/sending_test.go:79-89` | `make test` resets the mock providers the running stack uses; a campaign sending in dev loses the provider's memory of its keys mid-run. |
| **Low** | `planner/recording.go:68-79` | Recording failures are silent (also in evaluation 1). D18 promises answers are never lost. |
| **Low** | `campaign/options.go:64-65` | The marketer's rewrite request reaches the prompt without the guard that briefs and answers pass. Output is still checked, so the risk is content, not data. |
| **Low** | `sending/sender.go:156-157`, `sending/delivery.go:212` | Ignored errors: the query in `Start`, and the attempt insert. |
| **Low** | `docker-compose.yml:139`, `api/routes.go` | No authentication; the deliveries list shows names and cities. Bound to localhost and declared in the README, but the planned tunnel deployment must not ship like this. |
| **Low** | `campaign/service.go:323-325` | The minors warning uses the planning-time count while everything else is recounted at review. |

## 5. Decisions

| Decision | Assessment and question |
|---|---|
| **D04/D12 — typed JSON rule language, staged validation, Jet** | **Good, because** the model can only propose within a closed language and the database role enforces read-only independently. Is there a specific reason there is no OR, given that it forces a clarification for a common request? |
| **Two calls (read, then rule)** | **Good, because** the journal records a real constraint (the combined schema would not compile) and it separates understanding from formalising. **Questionable:** it is also why feedback and rule can disagree. Why not derive the "mapped" list from the rule in code? |
| **D15/D39 — counted clarification options** | **Good, because** the marketer chooses with numbers and the chosen option's rule is reused (`planning/service.go:146-156`). Why one AI call per option rather than one call returning all option rules? |
| **D17/D19/D23 — freeze at approval, recount, re-check consent at send** | **Good, because** it names the check-to-use gap and narrows only. At Insider we would also ask how long a frozen audience may wait before it must be recounted. |
| **D27/D30 — River, one queue per campaign** | **Good, because** enqueue is transactional with the status move and pause is a queue property. **Questionable:** why a queue per campaign rather than per channel with a campaign filter? How many queues can one client hold with thousands of campaigns? |
| **Limiter at 95/s** | **Good, because** the 5% margin came from a measured 101 at the provider. **Questionable:** in process only. Is there a specific reason not to use a shared token bucket in Postgres? |
| **D28 — always exactly one GSM-7 SMS, Turkish letters folded** | **Good, because** it is deterministic and cost-aware, and the provider enforces the same contract. **Questionable:** folding ş, ğ, ı changes the brand's text. Why not let the tenant choose UCS-2 at 70? |
| **Approval freezes; the marketer starts the send** | **Good** as a product choice, but it is undocumented and contradicts D30 and the README. What made you split them in the last commits? |
| **D18 — recordings as the keyless LLM** | **Good, because** the demo uses real model answers and the same decoding. **Questionable:** exact-text matching makes it brittle and the recordings sit in the repository. How do you keep them in step with the prompt version? |
| **D25 — 5 requests a day** | **Questionable:** why is this the default for someone running locally with their own key? |
| **D21 — no Restate** | **Good, because** the reasoning lists what it would give and why that is already covered at one instance per brand. |
| **D35/D37 — Atlas, full LGTM stack, dossier** | **Questionable** for a seven-day case: each is defensible, together they are a lot to own. Which would you remove first? |
| **D03 — a cell per brand** | **Questionable** as written: the text still says SQLite and no second cell exists. How would you prove isolation and roll a schema change across cells? |

## 6. Interview questions

1. **The provider accepted a message, your write failed, and the customer withdrew consent before the retry. What does the row say, and what should it say?** Strong: describes the current `skipped_no_consent` outcome, proposes recording the attempt before the consent check or checking the attempts table first, and distinguishes "sent" from "allowed now".
2. **You run two instances of the service. What breaks?** Strong: rate doubles, planning lock is per process, River itself is safe; proposes a shared limiter or one dispatch owner, and a database claim for planning.
3. **Walk me from "son 30 günde" to SQL. Who decides the dates?** Strong: the model writes `last_days`, code resolves it against one reference moment in the user's zone, values are bound parameters, the role cannot write.
4. **When can a valid rule be the wrong audience, and what catches it today?** Strong: dropped filters, mismatched windows; today only `unmapped` and "everyone" warnings; proposes comparing phrases to conditions and grading rule semantics in the eval.
5. **Your eval is 28/29. Which case fails and why did you ship it?** Strong: knows Q-NODATA, has looked at the raw answer, connects it to the strict decoder or explains otherwise, and says what the grader does not measure.
6. **Why does `ready` with a reason count as unusable?** Strong: explains the closed-union intent, acknowledges the cost, and separates "must reject" from "can normalise".
7. **How do you guarantee 160 characters when names differ?** Strong: check with the shortest form before approval, shorten per person in a fixed order, septet counting for extension characters, footer included, provider enforces the same.
8. **A campaign has five million recipients. What changes first?** Strong: batch the freeze and the enqueue, stream recipients, drop the per-finish row lock, batch consent reads, measure before changing the customer's database (D24).
9. **Which AI suggestion did you reject during the build, and how did you verify the alternative?** Strong: a concrete entry from the journal or sessions, with the test or measurement that decided it (for example the 101/s measurement, or Atlas trying to drop River's tables).
10. **What would you delete from this repository if you had to maintain it alone?** Strong: names specific parts and the cost of each, rather than defending everything.

## 7. Delta since evaluation 1

**Improved:**
- **Whole second half built:** message generation with streaming, checks and editing; approval with frozen recipients; River queue; two mock providers; rate limiting; send-time consent; retries; pause, stop and retry; live sending page; metrics. Eleven "Missing" rows are now "Done".
- **Reviewer handoff:** the README is real; `make test` installs client dependencies in the container (`Makefile:46`); keyless runs replay recorded answers instead of failing.
- **Earlier findings fixed:**
  - Counts share one snapshot (`crm/crm.go:100-102`).
  - Failed polls retry (`queries.ts:81-83`).
  - Interrupted attempts become retryable at start (`planning/service.go:279-292`).
  - "Everyone" and unmapped filters must be accepted before approval (`campaign/service.go:317-322`).
  - Q-FORGED is back in the eval set.

**Not improved:**
- A rule can still silently drop a filter the reading did not flag.
- The eval still grades only status and total, and now has a committed failure.
- Recording failures are still silent.
- D03 and D15 still carry the SQLite and sankey wording flagged last time.
- The spend limit still does not count model calls.
- No authentication, no CI, no frontend tests.
- `ai-sessions/` is still absent (pending by your note).
- The interval-boundary finding from evaluation 1 was not rechecked.

*Intended report path: `scc-docs/reviews/evaluations/2026-12-06-2-fable-5.2.md`. Returned as Markdown only; the repository was not modified.*
