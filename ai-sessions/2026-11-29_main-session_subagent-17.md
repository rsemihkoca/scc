# 2026-11-29_main-session_subagent-17

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 11:46

Read ~/Projects/InsiderCase/scc/scc-docs/reviews/2026-12-06-round3/brief.md and do exactly what it asks. It is a read-only review: do not edit any file, never read .env, do not run docker/make/sops. Your final message is the report and will be saved verbatim, so follow the report format in the brief.


> tool: Read — ~/Projects/InsiderCase/scc/scc-docs/reviews/2026-12-06-round3/brief.md

> result: 1	# Round 3 code review: campaign, sending, observability, client (proposer + bug hunter)
> 2	
> 3	You review the Smart Campaign Composer repository (Insider One case) at
> 4	~/Projects/InsiderCase/scc. Read only: do not edit any file, do not run docker / make /
> 5	sops, never read `.env`. You may run `go vet`, `go build` and `GOWORK=off`-free read commands.
> 6	
> 7	The owner's principles are the standard (DECISIONS.md D26, D10, D14, D22):
> 8	- Human readability first; the code explains and accounts for itself. OOP thinking, well-applied
> 9	  design patterns that make code easier to read.
>  … [2194 more characters]


> tool: Bash — Show commits and changed files since round 2

> result: c530645 D38 theme: fluid spacing and type scale (theme.css @theme), one map o...
> 5a18047 Sending on its own page (/briefs/:id/sending), sliding in sideways; s...
> 56d017d Deliveries list carries who they are for (name, city, masked phone an...
> 23da531 D37 end-to-end traceability: OpenTelemetry traces to Jaeger (request ...
> 674a8b7 Deliveries as a filterable list (status, channel, pages, live) with e...
> da11355 D28 revised: an SMS is always one SMS in standard GSM-7 characters (T...
> ea7f43f Live sending panel (per channel progress, sends per second, pause/res...
> 741f2af Observability: Prometheus … [11613 more characters]


> tool: Bash — Read sender and worker

> result:   1 │ // Package sending messages a campaign's frozen recipients (D17) through the SMS/email provider.
>   2 │ //
>   3 │ // Every delivery row is one River job (D27): River queues, retries, snoozes and rescues; what River
>   4 │ // cannot guarantee is ours and lives here:
>   5 │ //   - never twice: UNIQUE(campaign, contact, channel) on the rows, the delivery id as the provider's
>   6 │ //     idempotency key, the row marked sent and the job completed in one transaction, and a job whose
>   7 │ //     row is already final does nothing;
>   8 │ //   - at most RatePerSecond messages per channel, for all ca … [18665 more characters]


> tool: Bash — Read delivery, provider, list

> result:   1 │ package sending
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"errors"
>   6 │ 	"time"
>   7 │ 
>   8 │ 	pg "github.com/go-jet/jet/v2/postgres"
>   9 │ 	"github.com/jackc/pgx/v5"
>  10 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  11 │ 
>  12 │ 	"scc/brief-service/briefdb"
>  13 │ 	t "scc/brief-service/briefdb/table"
>  14 │ 	"scc/brief-service/campaign"
>  15 │ 	"scc/brief-service/observe"
>  16 │ )
>  17 │ 
>  18 │ // Status is where one delivery (one contact on one channel) is. The only list of them.
>  19 │ type Status string
>  20 │ 
>  21 │ const (
>  22 │ 	Pending               Status = "pending"
>  23 │ 	Sent             … [16793 more characters]


> tool: Bash — Read contacts, campaign model/store, schema

> result:   1 │ package crm
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"errors"
>   6 │ 	pg "github.com/go-jet/jet/v2/postgres"
>   7 │ 	ct "scc/dsl/crm/table"
>   8 │ 	"strconv"
>   9 │ 	"strings"
>  10 │ 
>  11 │ 	"github.com/jackc/pgx/v5"
>  12 │ 	"github.com/jackc/pgx/v5/pgxpool"
>  13 │ )
>  14 │ 
>  15 │ // Contacts reads, through the sender role (crm_sender), what one send needs right before it goes
>  16 │ // out (D23): the first name, the address and whether the contact still grants the channel.
>  17 │ type Contacts struct {
>  18 │ 	db *pgxpool.Pool
>  19 │ }
>  20 │ 
>  21 │ func NewContacts(db *pgxpool.Pool) *Contacts  … [24492 more characters]


> tool: Bash — Read campaign service and text rules

> result:   1 │ package campaign
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"errors"
>   6 │ 	"fmt"
>   7 │ 	"go.opentelemetry.io/otel/attribute"
>   8 │ 	"log/slog"
>   9 │ 	"scc/brief-service/observe"
>  10 │ 	"slices"
>  11 │ 	"strings"
>  12 │ 	"time"
>  13 │ 
>  14 │ 	"github.com/jackc/pgx/v5"
>  15 │ 
>  16 │ 	"scc/brief-service/audience"
>  17 │ 	"scc/brief-service/brief"
>  18 │ 	"scc/brief-service/budget"
>  19 │ 	"scc/brief-service/crm"
>  20 │ 	"scc/brief-service/planner"
>  21 │ 	"scc/brief-service/planning"
>  22 │ 	"scc/dsl/catalog"
>  23 │ 	"scc/dsl/compile"
>  24 │ 	"scc/dsl/pipeline"
>  25 │ 	"scc/dsl/rule"
>  26 │ )
>  27 │ 
>  … [21830 more characters]


> tool: Bash — Read observe, dossier, api sending, main

> result:   1 │ // Package observe is the service's metrics and request logs, in one place. Metrics are Prometheus
>   2 │ // (GET /metrics): the four golden signals for HTTP (traffic, errors, latency; saturation is the
>   3 │ // sending queue) and the domain's own: planning attempts, AI calls, deliveries, provider calls.
>   4 │ // Every request gets an id (X-Request-ID, taken from the caller or made here) that is in its log
>   5 │ // line and its response, so one request can be followed end to end.
>   6 │ package observe
>   7 │ 
>   8 │ import (
>   9 │ 	"crypto/rand"
>  10 │ 	"encoding/hex"
>  11 │ 	"log/slog"
>  12 │ … [26684 more characters]


> tool: Bash — Read API routes and campaign handlers

> result:  1 │ // Package api is the brief service's HTTP surface (Huma: typed handlers, request validation and an
>  2 │ // OpenAPI document built from the types). Every endpoint is registered in this file.
>  3 │ package api
>  4 │ 
>  5 │ import (
>  6 │ 	"context"
>  7 │ 	"log/slog"
>  8 │ 	"net/http"
>  9 │ 
> 10 │ 	"github.com/danielgtaylor/huma/v2"
> 11 │ 	"github.com/danielgtaylor/huma/v2/adapters/humago"
> 12 │ 	"golang.org/x/time/rate"
> 13 │ 
> 14 │ 	"scc/brief-service/brief"
> 15 │ 	"scc/brief-service/campaign"
> 16 │ 	"scc/brief-service/crm"
> 17 │ 	"scc/brief-service/dossier"
> 18 │ 	"scc/brief-service/observe"
> 19 │ 	"scc/ … [4836 more characters]


> tool: Bash — Read campaign API handlers and op usage

> result:   1 │ package api
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"errors"
>   6 │ 	"net/http"
>   7 │ 
>   8 │ 	"github.com/danielgtaylor/huma/v2"
>   9 │ 	"github.com/danielgtaylor/huma/v2/sse"
>  10 │ 
>  11 │ 	"scc/brief-service/campaign"
>  12 │ )
>  13 │ 
>  14 │ // The campaign endpoints: a brief's campaign, its messages (generated by the AI as a stream, or
>  15 │ // edited), and its approval.
>  16 │ 
>  17 │ type (
>  18 │ 	campaignID struct {
>  19 │ 		ID int64 `path:"id" minimum:"1"`
>  20 │ 	}
>  21 │ 	campaignOutput struct{ Body campaign.Details }
>  22 │ 	reviewOutput   struct{ Body campaign.Review }
>  23 │ 	editIn … [7287 more characters]


> tool: Bash — Read mock providers

> result:   1 │ // Package provider is the engine of the mock SMS provider and the mock email provider (two services,
>   2 │ // as in real life: sms/ and email/). It behaves like a real provider (errors, delays, 429 with
>   3 │ // Retry-After, responses lost after acceptance, malformed addresses rejected), so retry and
>   4 │ // rate-limit logic can be tested for real. Nobody is ever messaged. Each service brings its own API
>   5 │ // shape and address check (a Channel).
>   6 │ //
>   7 │ // Every fault is chosen deterministically from a hash of the idempotency key and how many times
>   8 │ // that key has been … [14441 more characters]


> tool: Bash — Inspect River source for snooze and queue APIs

> result: .github/
> docs/
> internal/
> riverdbtest/
> riverlog/
> 13 matches in 1 files:
> 
> /.../river@v0.51.2/client.go:2727:func (c *Client[TTx]) Queues() *QueueBundle { return c.queues }
> /.../river@v0.51.2/client.go:2734:func (c *Client[TTx]) QueueGet(ctx context.Context, name string) (*rivertype....
> /.../river@v0.51.2/client.go:2746:func (c *Client[TTx]) QueueGetTx(ctx context.Context, tx TTx, name string) (*...
> /.../river@v0.51.2/client.go:2771:func (c *Client[TTx]) QueueList(ctx context.Context, params *QueueListParams)...
> /.../river@v0.51.2/client.go:2798:func (c *Client[TTx]) QueueListTx(ctx context.Conte … [4865 more characters]


> tool: Bash — Check River snooze attempt handling and queue removal

> result: 	return errorHandlerRes != nil && errorHandlerRes.SetCancelled
> }
> 
> func (e *JobExecutor) reportResult(ctx context.Context, jobRow *rivertype.JobRow, res *jobExecutorResult) {
> 	var snoozeErr *rivertype.JobSnoozeError
> 
> 	marshalMetadataUpdates := func(metadataUpdates map[string]any) ([]byte, error) {
> 		if len(metadataUpdates) == 0 {
> 			return nil, nil
> 		}
> 
> 		metadataUpdatesBytes, err := json.Marshal(metadataUpdates)
> 		if err != nil {
> 			return nil, err
> 		}
> 
> 		return metadataUpdatesBytes, nil
> 	}
> 
> 	if res.Err != nil && errors.As(res.Err, &snoozeErr) {
> 		e.Logger.DebugContext(ctx, e.Name+": Job snooz … [3106 more characters]


> tool: Bash — List tests

> result: Exit code 1
> 42 matches in 4 files:
> 
> brief-service/tests/campaign_test.go:22:func TestNamesShortenToFitAndLimitsAreChecked(t *testing.T) {
> brief-service/tests/campaign_test.go:44:func TestAnSMSIsAlwaysOneSMSInStandardCharacters(t *testing.T) {
> brief-service/tests/campaign_test.go:56:func TestCampaignFromBriefToApproval(t *testing.T) {
> brief-service/tests/concurrency_test.go:26:func (g gate) Complete(ctx context.Context, c planner.Call, in planner.Input)...
> brief-service/tests/concurrency_test.go:34:func TestWhileABriefIsPlannedNobodyStartsASecondAttempt(t *testing.T) {
> brief-service/tests/concu … [4101 more characters]


> tool: Bash — Read approval test and selected sending tests

> result: func TestCampaignFromBriefToApproval(t *testing.T) {
> 	ctx := context.Background()
> 	plan, ai := newPlanning(t, reads(when("", readyReading)), rules(when("", caseRule)))
> 	v, err := plan.Create(ctx, "Son 30 günde sepete ekleyip almayan İstanbullulara %30 indirim")
> 	require.NoError(t, err)
> 
> 	reader, loaded := realCRM(t)
> 	writer := &plannertest.Scripted{Messages: []plannertest.Script{{JSON: messageJSON}}}
> 	svc := &campaign.Service{
> 		Store: campaign.NewStore(plan.Briefs.DB()), Briefs: plan.Briefs, Audience: audience.Service{Counter: reader},
> 		CRM: reader, Names: crm.NewNames(testdb.CRMSender(t)),  … [9445 more characters]


> tool: Bash — Read CRM reader changes, schema, roles, compose

> result: --- Changes ---
> 4 matches in 1 files:
> 
> scc-db/crm/init/01-schema.sql:18:first_name text NOT NULL,
> scc-db/crm/init/01-schema.sql:20:email      text NOT NULL UNIQUE,  -- may be malformed on purpose
> scc-db/crm/init/01-schema.sql:21:phone      text NOT NULL UNIQUE,  -- E.164 when valid
> scc-db/crm/init/01-schema.sql:49:channel    text NOT NULL CHECK (channel IN ('sms', 'email')),
> -- The brief service reads the CRM and never writes it: SQL-level read-only role.
> -- Local development credentials; the database is never published outside docker compose.
> CREATE ROLE crm_reader LOGIN PASSWORD 'crm-reader- … [1396 more characters]


> tool: Bash — Read FirstNames and compose settings

> result: 9 matches in 1 files:
> 
> scc-backend/brief-service/crm/crm.go:48:func NewReader(db *pgxpool.Pool) *Reader { return &Reader{db: db} }
> scc-backend/brief-service/crm/crm.go:51:func (r *Reader) Overview(ctx context.Context) (Overview, error) {
> scc-backend/brief-service/crm/crm.go:74:func (r *Reader) Catalog(ctx context.Context) (catalog.Catalog, error) {
> scc-backend/brief-service/crm/crm.go:101:func (r *Reader) Snapshot(ctx context.Context, f func(count audience.CountFun...
> scc-backend/brief-service/crm/crm.go:120:func (r *Reader) Recipients(ctx context.Context, q audience.Query) ([]Consent...
> scc-b … [2837 more characters]


> tool: Bash — Check CRM size and decisions

> result: 10 matches in 1 files:
> 
> DECISIONS.md:138:- Elendi (kullanıcının kararı, 6 Aralık): ciddi bir basitlik ve kod azalması ...
> DECISIONS.md:147:## D23 · [owner] gönderim anında yeniden kontrol edilir (TOCTOU)
> DECISIONS.md:173:## D27 · Gönderim kuyruğu: River (OSS)
> DECISIONS.md:184:- **[owner] gönderim anında (D23).**
> DECISIONS.md:187:## D28 · Bir SMS her zaman tek SMS, bir email tek email
> DECISIONS.md:204:Gönderim parçasında (ayrı fork) alındı; D17, D23, D27, D28 üzerine.
> DECISIONS.md:208:- **Asla iki kez (D27):** `UNIQUE(campaign, contact, channel)`; provider'a id...
> DECISIONS.md:209:- **Her sonuç kodda … [155 more characters]


> tool: Bash — Read decisions D27-D38

> result: ## D27 · Gönderim kuyruğu: River (OSS)
> Kullanıcının kararı (6 Aralık). Araştırma: `scc-docs/research/2026-12-06-river.md`.
> - Karar: Gönderim işleri River ile çalışır (Go, Postgres üstünde iş kuyruğu, MPL-2.0). Kendi gönderim tablomuz (`deliveries`) iş kayıtlarının yanında durur.
> - Neden River:
>   - **Transactional:** işler onayın kendi transaction'ında kuyruğa yazılır (`InsertManyTx`). Onay geri alınırsa iş de yoktur; ayrı bir outbox ve aktarıcı süreç yazmayız. Veritabanımız zaten Postgres: yeni bir altyapı (Redis, ayrı sunucu) gelmez.
>   - **Hazır sorumluluklar:** yeniden deneme ve backoff, 429 … [11102 more characters]


> tool: Bash — Check seed names against GSM alphabet; size client files

> result: 243 set()
>     1680 scc-client/src/api-types.ts
>       77 scc-client/src/api.ts
>       58 scc-client/src/generate.ts
>       29 scc-client/src/main.ts
>       13 scc-client/src/message.ts
>       88 scc-client/src/queries.ts
>       43 scc-client/src/steps.ts
>       38 scc-client/src/theme.ts
>       80 scc-client/src/components/DeliveryList.vue
>      105 scc-client/src/components/SendPanel.vue
>      158 scc-client/src/components/CampaignPanel.vue
>       59 scc-client/src/components/ReviewPanel.vue
>       16 scc-client/src/components/SendingView.vue
>       84 scc-client/src/components/TextEditor.vue
>       87 scc … [198 more characters]


> tool: Bash — Read client query, theme and sending components

> result:      1	// Server state, through TanStack Query: one cache keyed by what it holds. Loading, polling, retries
>      2	// and refreshing after a change are the library's; this file only says which data and when.
>      3	import { computed, type Ref } from 'vue'
>      4	import { useMutation, useQuery, useQueryClient } from '@tanstack/vue-query'
>      5	import { api, ApiError, type BriefView, type CampaignDetails } from '@/api'
>      6	
>      7	export const keys = {
>      8	  overview: ['overview'] as const,
>      9	  briefs: ['briefs'] as const,
>     10	  brief: (id: number) => ['brief', id] as const,
>     1 … [28901 more characters]


> tool: Bash — Read campaign, review, editor components and theme css

> result:      1	<script setup lang="ts">
>      2	// The campaign of a brief whose audience is ready: write the messages (the AI streams them into
>      3	// the previews) and edit them. Review and approval are on the next page.
>      4	import { computed, reactive, ref, toRef, watch } from 'vue'
>      5	import { useQueryClient } from '@tanstack/vue-query'
>      6	import { api, errorText, type CampaignDetails, type Message } from '@/api'
>      7	import { generate } from '@/generate'
>      8	import { length } from '@/message'
>      9	import { keys, useCampaign, useCampaignAction, type CampaignState } from '@/quer … [21097 more characters]


> tool: Bash — Read approve view, flow page, steps, router

> result:      1	<script setup lang="ts">
>      2	// The approval page: the audience counted now, the warnings to accept, and the approval that
>      3	// freezes the messages and the recipients.
>      4	import { useCampaign } from '@/queries'
>      5	import { computed } from 'vue'
>      6	import type { BriefView } from '@/api'
>      7	import FlowPage from '@/components/FlowPage.vue'
>      8	import ReviewPanel from '@/components/ReviewPanel.vue'
>      9	
>     10	const props = defineProps<{ view: BriefView }>()
>     11	const campaign = useCampaign(computed(() => props.view.brief.id))
>     12	const details = compute … [4535 more characters]


> tool: Bash — Check for dead code and run go vet

> result: scc-client/src/components/DeliveryList.vue:2:import { deliveryLabel, deliveryTone, toneText } from '@/theme'
> scc-client/src/components/SendPanel.vue:2:import { campaignTone, deliveryLabel, deliveryTone, toneBg } from '@/theme'
> scc-client/src/theme.ts:5:// s()/vs(): fluid sizes for inline styles (charts, bars), the CSS twin of theme.css: s(n) grows
> scc-client/src/theme.ts:6:// with the viewport's width, vs(n) with its height, between a phone and a wide screen.
> scc-client/src/theme.ts:12:export const toneText: Record<Tone, string> = {
> scc-client/src/theme.ts:15:export const toneBg: Record<Tone,  … [3524 more characters]


> tool: Bash — Read planner message, briefdb helpers, measured

> result:      1	package planner
>      2	
>      3	import (
>      4		"bytes"
>      5		"encoding/json"
>      6		"fmt"
>      7		"io"
>      8		"strings"
>      9		"unicode/utf8"
>     10	
>     11		"scc/dsl/llmschema"
>     12	)
>     13	
>     14	// Message is the AI's draft of a campaign's messages. Placeholders like {{first_name}} stay as
>     15	// written; the campaign package checks and renders them.
>     16	type Message struct {
>     17		SMS          string `json:"sms"`
>     18		EmailSubject string `json:"email_subject"`
>     19		EmailBody    string `json:"email_body"`
>     20	}
>     21	
>     22	// MessageSchema: the SMS first … [8278 more characters]


> tool: Bash — Check test fixtures and budget

> result: func (e *sendEnv) approved(channels []string, people ...contact) int64 {
> 	e.t.Helper()
> 	ctx := context.Background()
> 	var briefID, planID, campaignID int64
> 	require.NoError(e.t, e.brief.QueryRow(ctx, `INSERT INTO briefs (text, version, status, created_at) VALUES ('t', 1, 'audience_ready', now()) RETURNING id`).Scan(&briefID))
> 	require.NoError(e.t, e.brief.QueryRow(ctx, `INSERT INTO plans (brief_id, brief_version, reference_at, status, model, prompt_version, raw_output, result, duration_ms, created_at)
> 		VALUES ($1, 1, now(), 'ready', 'test', 'test', '', '{}', 0, now()) RETURNING id`, briefID).S … [4188 more characters]


### Claude · 2026-12-06 11:51

# Round 3 review: campaign, sending, observability, client

Root: `~/Projects/InsiderCase/scc`. Paths below are relative to it; backend paths are under `scc-backend/brief-service/` unless they start with `scc-`.

Method: read-only. I read every file named in the brief's focus list plus River v0.51.2 source in the module cache. `go vet ./...` is clean. No tests, docker or UI were run, so every UI behaviour below is from reading the code.

## 1. Bugs and risks (most severe first)

**B1. A delivery can stay `pending` forever and the campaign never completes.** `sending/worker.go:64-66, 84-85, 92-94, 103-106, 124-134`
- Only the `Unreachable` branch (`worker.go:114`) checks `job.Attempt >= job.MaxAttempts`. Every other error return is a plain error: `rows.load`, `contacts.Reach`, `limiters.Wait`, `rows.snooze`, a failed `finish`.
- River counts each as an attempt and discards the job after 8. The row stays `pending`, `completeIfDoneTx` never fires, and nothing re-enqueues (`Start`, `sender.go:146-163`, only re-adds queues).
- Scenario: the CRM database (a separate server) is unreachable for about 2 minutes during a send (backoff 1+2+4+8+16+32+60 s). `Reach` fails instantly, so the 20 workers burn through the whole queue. Every job of the campaign is discarded and the campaign shows "sending" with N pending for good.
- Same result when `JobTimeout` (30 s) cancels the context mid-call on the last attempt: `finish(ctx, …)` runs on a dead context.
- Fix:
  - Treat infrastructure errors (CRM or brief DB) as `river.JobSnooze(backoff)`, not as an attempt.
  - Add a reconcile step in `Start` and `Resume`: `InsertMany` a job for every `pending` row of a sending campaign. The unique-by-args option already skips rows with a live job, and discarded jobs are outside River's default unique states.
  - Add a test: CRM pool closed mid-send, then restored; the campaign completes.

**B2. An SMS can exceed one SMS: GSM-7 extension characters count as one.** `campaign/text.go:86, 118, 156`
- `€ ^ { } [ ] ~ | \` cost two septets each, but `Length` and `Personalize` count runes.
- Scenario: a 160-rune SMS containing "50€" is 161 septets, so two parts. Approval allows it, and D28 says that must never happen.
- The mock has the same blind spot (`scc-backend/mock-providers/provider/channels.go:34`), so no test can catch it.
- Fix: one `smsLength(text)` that adds 1 per rune in `gsm7Extended`, used by `Check` and `Personalize` for the sms spec, and the same count in the mock. Add a test with 159 characters plus `€`.

**B3. A name with a letter outside the fold table fails the delivery.** `sending/worker.go:141`, `campaign/text.go:131`
- `ToGSM(who.FirstName)` folds only the listed pairs. "María", "Zoé", "Łukasz" or a Cyrillic name leaves a non-GSM rune, the provider rejects with 400, and the person gets `failed`.
- The seed is safe: I checked all 243 strings in `scc-db/crm/seed/names.go` and none has such a character. This is latent for real CRM data.
- `Review` does not count these people, so the marketer is never told.
- Fix: after the fold, fall back deterministically (drop the name, or use a Unicode-decomposition strip) and count those people in the review warning.
- Related: `Personalize`'s `fits` result is ignored by all three callers (`worker.go:141, 144`, `service.go:335`). Either fail the delivery when `!fits` or delete the return value.

**B4. PII leaves the CRM boundary through `detail`.** `sending/worker.go:89`
- `fmt.Sprintf("%q is not a usable %s address", who.Address, …)` writes the raw phone or email into `deliveries.detail` in the brief database, which the `crm_reader`/`crm_sender` role split deliberately keeps free of personal data.
- It is returned unmasked by `GET /api/campaigns/{id}/deliveries` (`sending/list.go:25`), while `Person.Phone` and `Person.Email` on the same row are masked.
- It is also included in the dossier (`dossier/dossier.go:100-114`), which is explicitly meant to be handed to an AI.
- Fix: write "the phone is not a valid E.164 number" / "the email is not a valid address" with no value.
- Related, your call: the dossier's `Row.Person` carries full name and city. If the dossier goes to an external model, drop `Person` there and keep `contact_id`.
- Unverified: the `?person=<name>` search (`list.go:36`) probably lands in the otelhttp server span as a URL or query attribute and so in Jaeger. I did not check the otelhttp version's attributes. If so, filter it or strip the query.

**B5. Pause, resume and stop are two non-atomic steps.** `sending/sender.go:203-256`
- The status moves in one transaction, then `QueuePause` / `QueueResume` runs separately.
- Scenario: `Resume` commits `sending`, then `QueueResume` fails (pool blip). The campaign says "sending", the queue stays paused, and a second `Resume` returns `ErrBadTransition` because the status is no longer paused. It is stuck until a manual fix.
- `StopCampaign` has the same shape: the jobs never drain.
- Fix: River 0.51.2 has `QueuePauseTx` and `QueueResumeTx` (`client.go:2867, 2940`). Call them inside the same `pgx.BeginFunc` as `MoveTx`. This also deletes `Sender.move`.

**B6. After approval the approve page shows "Counting the audience now…" forever.** `scc-client/src/components/ReviewPanel.vue:17`
- `approved = status === 'approved'`, but the real flow goes `approved → sending` inside the approval transaction, so this is never true.
- `useReview` is disabled for non-drafts (`queries.ts:37`), and a disabled query with no data reports `isPending`.
- Scenario: click the "Approve" step on any sending or completed campaign.
- Fix: `status !== 'draft'`, as `CampaignPanel.vue:22` already does.

**B7. Review and Generate read the brief's latest plan, not the campaign's plan.** `campaign/service.go:151, 280`
- `campaign.go:12-13` and the schema comment promise the campaign never reads "the latest plan" again, and `campaigns.plan_id` exists.
- `Planned`, `Minors` and `Unmapped` come from `Briefs.LatestPlan` while the rule comes from `c.Rule`.
- Unverified whether a ready brief can get a newer plan today. If it can, the warnings describe a different rule than the one sent.
- Fix: load the plan by `c.PlanID`.
- The "minors" warning uses the planning-time count, not the recount. Either recount or label it "at planning".

**B8. Review binds one SQL parameter per SMS recipient.** `crm/crm.go:141-146`
- `IN ($1…$N)` exceeds Postgres's 65,535-parameter limit for an "everyone" campaign on a larger CRM, so review and approval return 500.
- Fix: `id = ANY($1::bigint[])`, one parameter. Apply the same in `crm/contacts.go:65` and `sending/list.go:65`.
- `list.go:58` silently truncates a name search to 1,000 contacts in arbitrary order. Searching "a" hides deliveries.

**B9. Every delivery continues the approval's trace.** `sending/sender.go:176`, `sending/worker.go:57`
- A 50k-recipient campaign is one trace with 150k+ spans (deliver, HTTP client, provider.receive). Jaeger cannot render that.
- D37 asked for continuation; a span link keeps the pointer without the single giant trace. `approvals.trace_id` and `delivery_attempts.trace_id` already cross-reference.
- Fix: `tracer.Start(ctx, …, trace.WithNewRoot(), trace.WithLinks(link))`.

**B10. A concurrent double approve returns 409 to the loser.** `campaign/service.go:352`
- Both requests pass the `ApprovalOf` check, and the second fails `Store.Approve` with `ErrBadTransition`.
- There is no double send: the unique constraint and the conditional `UPDATE` hold.
- Fix: on `ErrBadTransition`, re-read `ApprovalOf` and answer as the sequential path does.

**B11. Shutdown.** `main.go:160, 168-178`
- `ListenAndServe` returns as soon as `Shutdown` is called, so `run` returns while requests (including an SSE generation) are still draining.
- `sender.Stop(context.WithoutCancel(ctx))` has no deadline.
- Fix: wait for the shutdown goroutine, and give `Stop` the `cfg.ShutdownTimeout`.

**B12. Smaller items.**
- `main.go:145-156`: the gauge is registered before `err` from `sending.New` is checked. Its scan error is ignored, so a timeout reports 0 pending. It counts by `status` alone, which the `(campaign_id, status)` index does not serve.
- `sender.go:136-142`: `addQueue` marks the queue as added even when `Queues().Add` fails. Queues are never removed (`Queues().Remove` exists), so every finished campaign keeps a producer polling every 200 ms until restart.
- `api/campaign.go:100-103` with `scc-client/src/generate.ts:37`: a failed generation loses its status. A budget 429 or a 409 becomes `ApiError(500)`. Add `status` to `FailedEvent`.
- `delivery.go:210`: the attempt insert's error is dropped silently, and it runs on the job context, so a timed-out call often leaves no attempt row.
- `worker.go:132`: the `scc_deliveries_total` metric increments even when `finishTx` changed no row.
- `worker.go:144`: email subjects are shortened silently. Review counts SMS shortening only.
- Inherent, worth one line in the docs: a stop or a final failure after a lost answer records `cancelled` / `failed` although the provider may have delivered.

**Missing tests for case requirements.**
- B1: infrastructure failure mid-send.
- B2: septet counting.
- Concurrent approval (B10).
- The real `Service.Approve → EnqueueTx → sent` path. `campaign_test.go` runs with `OnApproved` nil, and `sending_test.go:135` fabricates the approval by SQL.
- Name shortening at send time, where the provider receives ≤160.
- The rate limit under retries and 429s. `sending_test.go:330` uses the reliable provider only.

## 2. Top proposals (gain/effort)

1. **Atomic controls (B5).** About 20 fewer lines and removes a stuck state.
   ```go
   // before: s.move(...); s.river.QueuePause(ctx, q, nil)
   // after:
   pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
       if err := campaign.MoveTx(ctx, tx, id, campaign.Pause); err != nil { return err }
       return s.river.QueuePauseTx(ctx, tx, queueOf(id), nil)
   })
   ```

2. **One helper for "statuses as SQL list".** The same loop is written four times: `campaign/store.go:122-125, 160-163`, `sending/delivery.go:100-103, 119-125`. Add `briefdb.Strings[S ~string](ss []S) []pg.Expression`. `completeIfDoneTx` and `Store.Approve` can then call a `MoveTx` variant that takes an extra condition instead of rebuilding the `UPDATE`.

3. **Channel as one value (open/closed).** `"sms"` / `"email"` literals decide behaviour in seven places: `sender.go:99`, `worker.go:140, 152`, `provider.go:51`, `delivery.go:185`, `crm/contacts.go:38`, and `SendPanel.vue:59`.
   ```go
   type channel struct {
       name    string
       limiter *rate.Limiter
       url     string
       valid   func(addr string) bool
       render  func(campaign.Message, crm.Reachable) Outgoing
       payload func(Outgoing) any
   }
   ```
   `worker.render`, `validAddress` and the branch in `Providers.Send` become lookups, and a third channel is one table entry.

4. **Outcome types carry their own record.** A new outcome currently edits two switches (`delivery.go:197-207`, `worker.go:99-118`). Give `Outcome` a `record() (kind, detail string)` method, so `attempt()` loses its switch and the fall-through `return fmt.Errorf("unknown provider outcome")` goes away.

5. **Split `worker.Work` (65 lines, 9 endings) along its own comment.** `gate(d)` for campaign status, `recheck(ctx, d)` for consent and address, `settle(ctx, job, d, outcome)`. `Work` then reads as four lines.

6. **Split `Service.Review` (80 lines).** `recipientsOf(matches, channels)` and `warningsFor(...)`. Read `s.Clock()` once: `service.go:288` and `:292` take two different "now" values for one review.

7. **`ChannelCounts` as `map[Status]int` initialised with every status.** Removes the 16-line `add` switch (`delivery.go:137-152`) and the hand-kept list in `SendPanel.vue:55`, which can iterate `deliveryLabel`. Trade-off: the OpenAPI type becomes a map. Take it only if you accept that.

8. **Move the pending gauge into `sending`** (`Sender.Pending`). `main.go` then no longer imports Jet and the table package.

9. **Client.**
   - Export the placeholder regex from `message.ts`; it is repeated at `message.ts:8, 9` and `CampaignPanel.vue:78`.
   - Put the grid template in one const; it is duplicated at `DeliveryList.vue:50, 54`.
   - Read the tenant name from the overview query instead of the hardcoded "L'Oréal · SMS" in `SmsPreview.vue:12`.

## 3. Things to delete

- `observe/trace.go:36-37, 48`: `OpProviderCall` and `OpRecoverOnBoot` are never used. The provider span comes from otelhttp.
- `campaign/service.go:43`: the `Service.Audience` field is never read. Remove its wiring at `main.go:120` and `tests/campaign_test.go:65`.
- `sending/delivery.go:37, 52, 58`: `delivery.Snoozes` is loaded and never read.
- `sending/sender.go:267-268` and `worker.go:73-74`: `errStopped` is used only for its text, and the "pending row + stopped campaign" branch cannot be observed because `StopCampaign` cancels all pending rows in the same transaction as the move. Keep it as a one-line defensive case or drop it.
- `scc-client/src/theme.ts:5-6, 33-38`: `s()`, `vs()` and `fluid` have no callers.
- `campaign/service.go:192-199`: `fixable` filters nothing. Inline it or name it `sentences`.
- `campaign/service.go:223`: `Check(m)` is computed twice.
- `campaign/text.go:114`: the `fits` return, if B3's enforcement is not adopted.

## 4. Readability issues

**Comments that lie or are stale.**
- `sending/list.go:16`, `api/sending.go:28` and `DeliveryList.vue:3` say "newest (change) first". The order is `id DESC`, so the first page is the last-queued rows, still pending while live.
- `sending/delivery.go:194-195`: "logged by the caller's metrics only". Nothing logs it.
- `dossier/dossier.go:18`: a `TraceURL` comment sits above `PlanStep`.
- `tests/campaign_test.go:33`: "sent long, accepted at approval" contradicts the revised D28.
- `main.go:1` and `api/routes.go:45` still describe only "briefs, clarification, audience".
- `observe/observe.go:54-56` describes `logged`, not `Requests`.
- `scc-backend/mock-providers/provider/serve.go:20`: the `Serve` doc sits on `config()`.
- `sending/worker.go:138`: "the rule the marketer accepted" is not true for subject shortening.
- `campaign/text.go:10`: "the client holds no copy" of the rules, but `message.ts` and `CampaignPanel.vue` hold the placeholder regex, and `CampaignPanel.vue:128` hardcodes "ş→s, ı→i, ç→c" and "D28" in user-facing copy.

**Names.**
- `worker.finish(…, s Status, …)` sits next to `w.s` (the Sender) in `worker.go:123-125`.
- `sent := time.Now()` at `worker.go:95` is the start time.
- `delivery.Campaign` holds a status; call it `CampaignStatus`.
- The table package is aliased `t`, which collides with test convention, and `dl, c, a, m, x` are used throughout.
- `campaign.ErrStaleVersion` is returned for "campaign already approved" (`store.go:84`). The message tells the user to reload, which will not help.

**Long lines.** `sender.go:58-60, 96-99, 151, 178, 189`, `store.go:139-140`, `list.go:75-78`, and `DeliveryList.vue:54-57`.

**Imports.** Standard library, third-party and own packages are interleaved in `sender.go:16-40`, `worker.go:3-20`, `campaign/service.go:3-26` and `main.go:5-34`. goimports grouping fixes it.

**Clocks.** `finishTx` writes the injected clock (`delivery.go:82`) while `snooze` and `StopCampaign` write `pg.NOW()` (`delivery.go:114`, `sender.go:242`). `updated_at` has two sources.

## 5. Keep

- The never-twice chain: `UNIQUE(campaign, contact, channel)`, delivery id as idempotency key, `finishTx` + `JobCompleteTx` in one transaction, the no-op on a final row, and unique-by-args jobs. Each layer has a test (`sending_test.go:232-300`).
- Approval, recipient freeze and enqueue in one transaction through `OnApproved`, with the rollback test.
- `campaign.Moves` as the single lifecycle table, with `TestCampaignMovesFollowTheTable`.
- The `Work` doc block listing every ending, and `Outcome` as a closed sum type.
- `pace()` with its measured reason, and the rate asserted at the provider rather than at the sender.
- Fail-closed consent (an unknown contact is skipped), and the separate `crm_sender` role with column grants.
- Warning ids that embed the counts (`changed:%d`, `shortened:%d`), so an approval is bound to the numbers the marketer saw.
- `Spec` served to the editor, with the fold table shared through the API.
- The deterministic mock: faults hashed from key and attempt, `/stats` as the test oracle.
- `observe.Op` with required attributes, `LogHandler`, and trace ids stored with plans, approvals and attempts.
- `theme.ts` typed `Record<status, Tone>`: a new status fails to compile until it is given a tone.
- TanStack Query as the only server-state cache.
