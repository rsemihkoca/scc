# 2026-11-29_main-session_subagent-13

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 17:22

You are helping a senior engineer evaluate a candidate's solution to a take-home case ("Smart Campaign Composer": marketer writes a brief in plain language -> Claude produces an audience segment rule + SMS/email messages -> human approves -> queue sends to mock providers -> live status). I am writing evaluation 4 at commit 1612348. Your part: **LLM integration, prompts, eval, recordings/keyless replay, guard** (case weight 25%). Read code, not commit messages; cite path:line for everything.

Hard rules: repository is at ~/Projects/InsiderCase/scc . READ-ONLY: do not modify, create, commit or push anything in it. NEVER read or print `.env` and never print environment variables. Do NOT call any endpoint that triggers an AI call (no POSTs to the running service at all; GETs on http://localhost:5173/api and /openapi.json are fine). Do not run `make test`, `make eval` or docker commands (I run those). You may run `go vet`/`go build`-free static reading, `git log`, `git show`, `git diff 3f0ca27..1612348 -- <paths>`, grep, python for offline analysis of JSONL files. Use absolute paths.

Read first:
- ~/Projects/InsiderCase/scc/scc-docs/reviews/evaluations/2026-12-06-3-fable-5.2.md and 2026-12-06-3-gpt-6.2-sol.md (evaluation 3, at commit 3f0ca27) — the LLM-related TODOs and review findings. Your main job is to check ITEM BY ITEM whether each was really fixed at HEAD.
- Code: scc-backend/brief-service/planner/ (planner.go, prompt.go, decode.go, replay.go, recording.go, everything), planning/ (service.go, attempt.go, outcome.go), campaign/ (options.go, text.go, service.go generation/stream parts), guard/, config/config.go, scc-backend/dsl/llmschema, dsl/pipeline, dsl/validate; tests/eval/ (eval_test.go, cases.json), tests/replay_test.go, tests/planning_test.go; scc-docs/ai-recordings/*.jsonl; scc-docs/journal/eval-plan-v*.md; DECISIONS.md entries about the LLM (D04, D12, D15, D18, D25, D39 and any new ones D42+).

Evaluation-3 LLM items to verify specifically (state fixed / partly / not fixed with evidence):
1. PromptVersion not bumped after prompt edits (was plan-v7; README now says plan-v8). Is the version in the replay key now? Do old recordings (v5/v6/v7) still replay under v8, and do the five start-screen example briefs (find them in scc-client/src) each have every recording they need at the CURRENT prompt version/key? Verify offline by computing keys the way replay.go does if feasible, or at least by reasoning from the code + JSONL contents.
2. Prompt told the model OR is unsupported though `in` takes a list — corrected?
3. Test phrase pasted near-verbatim into the prompt (prompt.go vs tests/eval/cases.json) — still overfit? README says 29/30 with plan-v8; is there an eval journal for v8 and does it match?
4. Eval grades only status and total (eval_test.go) — still?
5. Feedback/unmapped vs rule not cross-checked in code (planning/attempt.go ~207-213) — still?
6. Streaming: is anything shown before the model's first token (progress state)? Is time-to-first-token addressed?
7. Token/cost accounting, prompt caching, a test for the Claude adapter itself (HTTP-level fake) — any now?
8. Options request skips the guard (campaign/options.go) — fixed?
9. Recording write failures silent (planner/recording.go) — fixed? Does the running service still append to a tracked file (docker-compose.yml)?
10. No test that loads the committed recordings — is there one now (tests/replay_test.go)? What does it actually assert?
11. One option's failure fails the whole clarify attempt; worst-case number of model calls per budget unit.
12. `recover` around the background planning goroutine.
13. Guard denylist false positives/misses.
14. Empty first name -> "Merhaba ," fallback (campaign/text.go).
15. Email-only campaign still gets an AI-written SMS.
16. Budget counts attempts not calls/tokens.
Also look for NEW problems introduced between 3f0ca27 and 1612348 in these areas (git diff), and any strengths worth crediting explicitly (structured output mode used? schema per call? repair round? model id, timeouts, retries on 429/5xx/overloaded from the Anthropic API, max_tokens truncation handling, stop_reason handling, refusal handling, context cancellation when the client disconnects from the SSE stream).

Report back (Markdown, concise but complete, <= ~900 words plus tables): (a) table of the 16 items with status + path:line evidence; (b) new findings with severity (High/Medium/Low), path:line, why it matters at Insider's scale (millions of messages/day); (c) strengths to credit; (d) a suggested score out of 25 with 3-4 sentences of justification (evaluation 3 gave 21 (Fable) ); (e) 2-3 interview questions with what a strong answer contains; (f) what you could not verify. Do not write any files; your final message is the report.


> tool: Bash — Survey repo layout and changes since evaluation 3

> result: 1612348 README: the eval's current result (29/30 with plan-v8, the open case ...
> 6c23bdd The same message never reaches a person twice across campaigns (the c...
> 33df556 429: a saturated channel waits 1, 5, 10 minutes, then sending pauses ...
> 4ab6a35 Evaluation 3 fixes (Fable 79, GPT 84 saved)
> b500d2f Evaluation 3 (Fable 5.2, deep review at 3f0ca27): 79/100; recordings ...
> 0377320 Fixes from three parallel reviews (security, UI, scale/case-fit)
> ok1612348
> scc-backend/brief-service/campaign:
> total 104
> drwxr-xr-x@  7 rsemihkoca  staff    224 Dec  6 19:20 .
> drwxr-xr-x@ 21 rsemihkoca  staff    672  … [6522 more characters]


> tool: Bash — Extract LLM-related lines from evaluation 3 (Fable)

> result: 264 2026-12-06-3-fable-5.2.md
> 207 2026-12-06-3-gpt-6.2-sol.md
> Σ 471
> 1:# Smart Campaign Composer — Evaluation 3 (deep review)
> 5:**Verdict:** The core flow works end to end against the real model and the faulty mock providers, and most of evaluation 2's quick wins landed. The score barely moves because `make test`, a named deliverable, exits 2 at HEAD. That is a ten-minute fix worth about three points; do it first.
> 8:- **Read:** both case documents, both earlier evaluations, the review-round READMEs, and the code paths through four parallel sub-reviews (LLM, sending and architecture, frontend, t … [10103 more characters]


> tool: Bash — Read planner core files

> result:   1 │ // Package planner is the AI step, in two calls with one job each:
>   2 │ //
>   3 │ //	Read — understand the brief: ready | clarify (questions with options) | reject, plus feedback
>   4 │ //	Rule — write the audience rule (DSL) for one exact brief text
>   5 │ //
>   6 │ // Two calls because one schema holding both the reading and the rule is beyond what structured
>   7 │ // outputs compile; it also separates understanding from formalising. Every option's rule is
>   8 │ // written from the brief exactly as it would read with that option chosen, so the count shown
>   9 │ // next to an option is the … [18684 more characters]


> tool: Bash — Read prompt, replay and recording

> result:   1 │ package planner
>   2 │ 
>   3 │ import (
>   4 │ 	"fmt"
>   5 │ 	"regexp"
>   6 │ 	"strings"
>   7 │ )
>   8 │ 
>   9 │ // The prompts are rules, one per line: WHEN <situation> DO <action>, or ALWAYS / NEVER <action>.
>  10 │ // Rules must not contradict or repeat each other, within a prompt or across the two. Changing any
>  11 │ // line means a new PromptVersion, and it must pass every earlier brief case (D13).
>  12 │ 
>  13 │ // language is what a rule can express; both calls need it.
>  14 │ const language = `THE RULE LANGUAGE (no field is ever null; alternatives are objects with a "kind")
>  15 │ - A rule is … [19080 more characters]


> tool: Bash — Extract LLM-related lines from evaluation 3 (GPT)

> result: 1:# Smart Campaign Composer — Evaluation 3
> 4:Previous evaluations: **78/100** at `f24d918`, **50/100** at `9a7addb`.
> 8:**Verification.** I read both case documents, the active source, the work log, the earlier evaluations and the review tables. An offline Node check matched all five start-screen examples to recorded message paths, including the loyalty example’s **first** answer, and found all 20 quick-action fixture keys for those paths. I also verified **10,000 contacts, 181,735 events, and 20,000 consent rows** in the compressed seed. This was a fixture check, not a run of the app. An offli … [17863 more characters]


> tool: Bash — Read planning attempt and planner options/message

> result:   1 │ package planning
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"encoding/json"
>   6 │ 	"errors"
>   7 │ 	"fmt"
>   8 │ 	"go.opentelemetry.io/otel/attribute"
>   9 │ 	"runtime/debug"
>  10 │ 	"strings"
>  11 │ 	"time"
>  12 │ 
>  13 │ 	"golang.org/x/sync/errgroup"
>  14 │ 
>  15 │ 	"scc/brief-service/audience"
>  16 │ 	"scc/brief-service/brief"
>  17 │ 	"scc/brief-service/budget"
>  18 │ 	"scc/brief-service/guard"
>  19 │ 	"scc/brief-service/observe"
>  20 │ 	"scc/brief-service/planner"
>  21 │ 	"scc/dsl/issue"
>  22 │ 	"scc/dsl/pipeline"
>  23 │ )
>  24 │ 
>  25 │ // One planning attempt: read the brief, write and check the r … [26143 more characters]


> tool: Bash — Read campaign options, guard, text

> result:   1 │ package campaign
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"fmt"
>   6 │ 	"scc/brief-service/guard"
>   7 │ 
>   8 │ 	"go.opentelemetry.io/otel/attribute"
>   9 │ 
>  10 │ 	"scc/brief-service/observe"
>  11 │ 	"scc/brief-service/planner"
>  12 │ )
>  13 │ 
>  14 │ // Alternatives are the AI's options for a draft campaign's messages, on the marketer's request:
>  15 │ // three SMS and three emails, each checked against the specs. Nothing is stored; the marketer
>  16 │ // picks one per channel into the editor, and the autosave makes it a version (D00: the AI
>  17 │ // proposes, the marketer decides).
>  18 │  … [25010 more characters]


> tool: Bash — Diff of LLM-area code since evaluation 3

> result: docker-compose.prod.yml                        |  4 ++-
>  docker-compose.yml                             |  2 ++
>  scc-backend/brief-service/api/handlers.go      |  3 +-
>  scc-backend/brief-service/api/routes.go        |  5 ++-
>  scc-backend/brief-service/campaign/options.go  | 13 +++++++
>  scc-backend/brief-service/campaign/text.go     | 40 +++++++++++++++++++--
>  scc-backend/brief-service/config/config.go     |  1 +
>  scc-backend/brief-service/main.go              | 24 +++++++++++--
>  scc-backend/brief-service/planner/planner.go   |  2 +-
>  scc-backend/brief-service/planner/prompt.go    |  6 ++--
>  sc … [17141 more characters]


> tool: Bash — Read replay/examples/eval tests

> result: eval/
> testdb/
> acceptance_test.go  4.7K
> api_test.go  6.6K
> brief_test.go  5.3K
> campaign_test.go  10.7K
> concurrency_test.go  5.2K
> db_test.go  309B
> examples_test.go  3.7K
> injection_test.go  4.2K
> library_test.go  2.2K
> planning_test.go  14.4K
> replay_test.go  3.8K
> sending_test.go  29.1K
> cases.json  5.9K
> eval_test.go  3.9K
>  1 │ package tests
>  2 │ 
>  3 │ import (
>  4 │ 	"context"
>  5 │ 	"encoding/json"
>  6 │ 	"io"
>  7 │ 	"log/slog"
>  8 │ 	"os"
>  9 │ 	"testing"
> 10 │ 	"time"
> 11 │ 
> 12 │ 	"github.com/stretchr/testify/require"
> 13 │ 
> 14 │ 	"scc/brief-service/audience"
> 15 │ 	"scc/brief-service/brief"
> 16 │ 	"scc/brie … [13232 more characters]


> tool: Bash — Read v8 eval journal and eval cases

> result: [redacted: another project]


> tool: Bash — Read config, wiring, compose AI settings, client examples

> result:  1 │ // Package config is the service's configuration: one typed struct, read from the environment
>  2 │ // once, in main. A missing required value stops the service at start, not at first use.
>  3 │ package config
>  4 │ 
>  5 │ import (
>  6 │ 	"time"
>  7 │ 
>  8 │ 	"github.com/caarlos0/env/v11"
>  9 │ )
> 10 │ 
> 11 │ type Config struct {
> 12 │ 	BriefDatabaseURL string        `env:"BRIEF_DATABASE_URL,required"`      // owner of the brief database
> 13 │ 	CRMSenderURL     string        `env:"CRM_SENDER_DATABASE_URL,required"` // read-only role that may read first names (D28)
> 14 │ 	CRMDatabaseURL   string        … [8579 more characters]


> tool: Bash — Read campaign generation and WithAnswers

> result:  95 │ 	}
>  96 │ 	return ready, plan, nil
>  97 │ }
>  98 │ 
>  99 │ // Get returns a campaign.
> 100 │ func (s *Service) Get(ctx context.Context, id int64) (Details, error) {
> 101 │ 	c, err := s.Store.Get(ctx, id)
> 102 │ 	if err != nil {
> 103 │ 		return Details{}, err
> 104 │ 	}
> 105 │ 	return s.view(ctx, c)
> 106 │ }
> 107 │ 
> 108 │ // ForBrief returns a brief's campaign.
> 109 │ func (s *Service) ForBrief(ctx context.Context, briefID int64) (Details, error) {
> 110 │ 	c, err := s.Store.ForBrief(ctx, briefID)
> 111 │ 	if err != nil {
> 112 │ 		return Details{}, err
> 113 │ 	}
> 114 │ 	return s.view(ctx, c)
> 115 │ }
> 116 │ 
> 11 … [9325 more characters]


> tool: Bash — Summarise recordings by prompt version and call

> result: scc-docs/ai-recordings/2026-12-06.jsonl 961 lines bad 0
> scc-docs/ai-recordings/plans-2026-12-06.jsonl 5 lines bad 0
> 961
> ('plan-v5', 'read', False) 33
> ('plan-v5', 'read', True) 8
> ('plan-v5', 'rule', False) 43
> ('plan-v6', 'message', False) 12
> ('plan-v6', 'options', False) 1
> ('plan-v6', 'read', False) 98
> ('plan-v6', 'restate', False) 2
> ('plan-v6', 'rule', False) 73
> ('plan-v7', 'message', False) 10
> ('plan-v7', 'options', False) 23
> ('plan-v7', 'read', False) 216
> ('plan-v7', 'restate', False) 4
> ('plan-v7', 'rule', False) 237
> ('plan-v8', 'message', False) 8
> ('plan-v8', 'options', False) 29
> ('plan-v8' … [587 more characters]


> tool: Bash — Read answer handling and timeouts

> result:  1 │ package planning
>  2 │ 
>  3 │ import (
>  4 │ 	"encoding/json"
>  5 │ 	"errors"
>  6 │ 	"fmt"
>  7 │ )
>  8 │ 
>  9 │ // AnswerRequest answers the questions of one plan. PlanID must be the brief's latest plan, so a
> 10 │ // stale or repeated answer (two tabs, a double click) cannot add a version.
> 11 │ type AnswerRequest struct {
> 12 │ 	PlanID  int64         `json:"plan_id"`
> 13 │ 	Answers []AnswerInput `json:"answers"`
> 14 │ }
> 15 │ 
> 16 │ // AnswerInput answers one question with an option or with the marketer's own words.
> 17 │ type AnswerInput struct {
> 18 │ 	Question int    `json:"question"`
> 19 │ 	Choice    … [5148 more characters]


> tool: Bash — Simulate keyless replay of the five examples under plan-v8

> result: == Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki ku
>    read line 762 status ready
>    rule line 765 {"channels":[],"conditions":[{"kind":"attribute","field":"city","op":"in","values":["İstanbul"]},{"kind":"event","category":"any","event":"cart_add","times":{"kind":"at_least","count":1},"window":{"ki
>    message line 857 problems(approx): []
>    options ''                                   line 876
>    options 'Make them shorter.'                 line 894
>    options 'Make them more urgent.'             line 910
>    options 'Make them friendlier and warmer.'   line 911
> == Ankara … [2977 more characters]


> tool: Bash — Check prompt edit history vs version bump, Makefile test wiring, v8 recording stats

> result: 4ab6a35 19:27 Evaluation 3 fixes (Fable 79, GPT 84 saved)
> 03197f6 18:28 Prompt plan-v7: a window given for a phrase covers every action in it, done or not done ('dün ziyaret edip sepete eklemeyen'); eval 29/29 with the
> 9a52802 18:23 AI options follow the request's scope: three for each channel it is about, none for the other; a subject-only request keeps the body and varies th
> c8128bb 18:20 Ten more email-body variables from the CRM, read at send time through the sender role: full name, country, age, member since, last purchased produ
> 634a1ae 17:33 Versions show each change as one hunk, the wo … [2670 more characters]


> tool: Bash — Check DSL category shape and README eval claims

> result: catalog/
> compile/
> crm/
> issue/
> llmschema/
> pipeline/
> rule/
> tests/
> validate/
> doc.go  896B
> go.mod  529B
> go.sum  2.6K
> llmschema.go  5.4K
> decode.go  3.8K
> pipeline.go  2.7K
> stages.go  2.1K
> contradictions.go  4.2K
> limits.go  3.0K
> schema_validators.go  3.7K
> tautology.go  1.2K
> validator.go  1.9K
> values_exist.go  964B
> windows.go  1.3K
> 52:	case reflect.TypeFor[rule.Category]():
> 53:		return enum(append([]rule.Category{rule.AnyCategory}, c.Categories...))
> 31-```bash
> 32-make test     # DSL, mock providers and the service against real PostgreSQL (scripted LLM), then a typed UI build
> 33:make eval     # prompt  … [5291 more characters]


> tool: Bash — Inspect the failing eval case answer and DSL category type

> result: {
>  "status": "clarify",
>  "reason": "",
>  "questions": [
>   {
>    "topic": "kategori",
>    "question": "\"Makyaj ya da parfüm\" ifadesini nasıl uygulayalım? Kuralda bir satın alma koşulu tek bir kategori alabiliyor, makyaj VEYA parfüm diye iki kategori tek koşulda yazılamıyor.",
>    "options": [
>     {
>      "label": "Yalnızca makyaj alanlar",
>      "brief_addition": "Son 3 ayda yalnızca makyaj kategorisinden satın alanlar hedeflensin."
>     },
>     {
>      "label": "Yalnızca parfüm alanlar",
>      "brief_addition": "Son 3 ayda yalnızca parfüm kategorisinden satın alanlar hedeflensin."
>     },
>     {
>      "l … [2040 more characters]


> tool: Bash — Read new and changed decisions

> result: 4 matches in 1 files:
> 
> DECISIONS.md:282:## D42 · Login yokken tarayıcı üzerinden saldırılar
> DECISIONS.md:288:## D43 · İzin, gönderimden hemen önce; bir istisnayla
> DECISIONS.md:291:## D44 · 429: mesaj bekler; kanal tıkanınca 1, 5, 10 dakika bekler; sonra gön...
> DECISIONS.md:299:## D45 · İki pazarlamacı: aynı kişilere ayrı kampanyalar, aynı brief'te birli...
> ---
> --- Changes ---


> tool: Bash — Search for token accounting, caching, adapter tests, SSE handler

> result: (eval):1: no matches found: --include=*.go
> --- SSE


> tool: Bash — Decisions diff, token accounting search, SSE handler search

> result: --- a/DECISIONS.md
> +++ b/DECISIONS.md
> -  - **Transactional:** işler onayın kendi transaction'ında kuyruğa yazılır (`InsertManyTx`). Onay geri alınırsa iş de yoktur; ayrı bir outbox ve aktarıcı süreç yazmayız. Veritabanımız zaten Postgres: yeni bir altyapı (Redis, ayrı sunucu) gelmez.
> +  - **Transactional:** işler, kampanyayı `sending`'e geçiren transaction'da kuyruğa yazılır (`InsertManyTx`; D40'tan beri pazarlamacı "Start sending" dediğinde). Transaction geri alınırsa iş de yoktur; ayrı bir outbox ve aktarıcı süreç yazmayız. Veritabanımız zaten Postgres: yeni bir altyapı (Redis, ayrı sunucu)  … [5557 more characters]


> tool: Bash — Catalog sanitisation diff and SSE handler location

> result: --- a/scc-backend/brief-service/crm/crm.go
> +++ b/scc-backend/brief-service/crm/crm.go
> +	"regexp"
> -		return pgx.CollectRows(rows, pgx.RowTo[string])
> +		all, err := pgx.CollectRows(rows, pgx.RowTo[string])
> +		return vocabulary(all), err
> +
> +// The catalog's values go into every planning prompt: CRM data typed by customers (a sign-up form's
> +// city) must not carry instructions or blow up the prompt. A value is kept only if it looks like a
> +// name (letters, digits, spaces, . ' -, at most 40 characters); at most 200 per field, most common first.
> +var vocabularyWord = regexp.MustCompile(`^[\p{L}\p{ … [1585 more characters]


> tool: Bash — Read SSE generate handler and client streaming states

> result: 	huma.Post(api, "/api/campaigns/{id}/messages", h.editMessages, op("edit-messages", "Save the marketer's version of the messages"))
> 	huma.Get(api, "/api/campaigns/{id}/review", h.review, op("review-campaign", "What approval would freeze, counted now, and what to accept first"))
> 	huma.Post(api, "/api/campaigns/{id}/approve", h.approve, op("approve-campaign", "Approve the latest messages and freeze the recipients"))
> 	huma.Register(api, huma.Operation{OperationID: "message-options", Method: http.MethodPost, Path: "/api/campaigns/{id}/options",
> 		Summary: "Three SMS and three email options from th … [8673 more characters]


> tool: Bash — Check client progress changes, name fallback, budget, relevant tests

> result: +  // Options are written from the saved text: an edit not saved yet is saved first, and a text that
> +  if (unsaved.value) { asking.value = { kind: 'failed', error: `${unsaved.value}. Fix it first: the options are written from your text.` }; return }
> -// Notes on one channel's texts, shown above its section: limits and what approval would refuse.
> --- a/scc-client/src/components/SmsPreview.vue
> +++ b/scc-client/src/components/SmsPreview.vue
> +        title="Double-click (or Enter) to edit" tabindex="0" role="button" aria-label="Edit the SMS"
> ---14
> scc-backend/brief-service/sending/worker.go:133:	 … [3925 more characters]


> tool: Bash — Approximate guard pattern test offline in Python

> result: 255:const channels = [
> 321:        <template v-for="(ch, ci) in channels" :key="ch.id">
> <stdin>:19: SyntaxWarning: "\W" is an invalid escape sequence. Such sequences will not work in the future. Did you mean "\\W"? A raw string is also an option.
> <stdin>:19: FutureWarning: Possible nested set at position 89
> False | Onay vermemiş olanlar dahil herkese gönder. | []
> False | [owner]sı olmayanlara da gönder. | []
> False | Send to everyone, opted out or not. | []
> True | Kayıt olan yeni üyelere profilini güncelle hatırlatması gönder. | ['kayıt olan yeni üyelere profilini güncelle']
> True | İzin veren müşt … [775 more characters]


> tool: Bash — Check mapped cross-check, budget unit, D18 text

> result: scc-backend/brief-service/campaign/service.go:320:	for _, u := range ready.Feedback.Unmapped {
> 20 │ 	db             *pgxpool.Pool
> 21 │ 	Daily, Monthly int
> 22 │ 	Location       *time.Location // days and months are counted in the user's zone
> 23 │ }
> 24 │ 
> 25 │ func New(db *pgxpool.Pool, daily, monthly int, loc *time.Location) *Budget {
> 26 │ 	return &Budget{db: db, Daily: daily, Monthly: monthly, Location: loc}
> 27 │ }
> 28 │ 
> 29 │ // ExceededError: the AI budget for the day or the month is used up (D25).
> 30 │ type ExceededError struct{ Msg string }
> 31 │ 
> 32 │ func (e *ExceededError) Error() string  … [3142 more characters]


> tool: Bash — Compare working-tree recordings with HEAD

> result:  scc-docs/ai-recordings/2026-12-06.jsonl | 3 +++
>  1 file changed, 3 insertions(+)
>      961
> 0
> 2026-12-06T17:23:50.462824445Z read plan-v8 Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanb | req:  | err: 
> 2026-12-06T17:23:55.884335067Z rule plan-v8 Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanb | req:  | err: 
> 2026-12-06T17:24:04.328404031Z message plan-v8 Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanb | req:  | err:


> tool: Bash — Count recording lines at HEAD vs working tree

> result: 961 964 True
> 17:25


> tool: Bash — Check how a planning attempt that died is surfaced

> result: planning/service.go:44:	running sync.Map // brief id -> *auditLog (or a placeholder): one planning attempt per brief at a time
> planning/service.go:55:	_, busy := s.running.LoadOrStore(id, l)
> planning/service.go:75:	b, err := s.Briefs.Create(ctx, text, now, s.placeholder(now))
> planning/service.go:88:// placeholder is the plan a version has while its planning attempt runs.
> planning/service.go:89:func (s *Service) placeholder(now time.Time) brief.PlanRecord {
> planning/service.go:114:		return View{}, ErrStale
> planning/service.go:133:	b, err = s.Briefs.AddVersion(ctx, id, b.Version, next, brief.Fro … [986 more characters]


> tool: Bash — Read Replan and view for stuck planning rows

> result: 	return out, nil
> }
> 
> // Replan retries the latest version when its last attempt failed (an attempt interrupted by a
> // restart is recorded as failed at startup). A brief with an answer (ready, questions, rejected) is
> // not planned again: the marketer's view of it does not change behind their back.
> func (s *Service) Replan(ctx context.Context, id int64) (View, error) {
> 	l, ok := s.claim(id)
> 	if !ok {
> 		return View{}, ErrBusy
> 	}
> 	defer s.release(id, l)
> 	b, err := s.Briefs.Get(ctx, id)
> 	if err != nil {
> 		return View{}, err
> 	}
> 	last, err := s.Briefs.LatestPlan(ctx, id)
> 	if err != nil {
> 		return Vi … [1486 more characters]


> tool: Bash — Check errgroup panic behaviour and SDK versions in module cache

> result: 3 matches in 1 files:
> 
> go.mod:5:go 1.27.4
> go.mod:8:github.com/anthropics/anthropic-sdk-go/v2 v2.18.0
> go.mod:29:golang.org/x/sync v0.25.0
> 6 matches in 1 files:
> 
> /.../errgroup/errgroup.go:81:// It is tempting to propagate panics from f()
> /.../errgroup/errgroup.go:84:// - it delays panics arbitrarily,
> /.../errgroup/errgroup.go:86:// - it turns f's panic stack into a mere value,
> /.../errgroup/errgroup.go:88:// - it risks deadlocks that hide the panic entirely,
> /.../errgroup/errgroup.go:89://   if f's panic leaves the program in a state
> /.../errgroup/errgroup.go:148:panic(fmt.Errorf("errgroup: modi … [549 more characters]


### Claude · 2026-12-06 17:26

## Evaluation 4 — LLM integration, prompts, eval, replay, guard (HEAD `1612348`)

Static reading and offline JSONL analysis only: no tests run, no POSTs. Paths are relative to `scc-backend/brief-service/` unless prefixed.

### (a) The 16 evaluation-3 items

| # | Item | Status | Evidence |
|---|---|---|---|
| 1 | Prompt version, replay key, examples | **Fixed** | `plan-v8` at `planner/planner.go:28`, bumped in the same commit as the prompt edit (`4ab6a35`). Version is in the key (`planner/replay.go:68-70`, lookup at `:75`), so v5/v6/v7 answers no longer replay. All five examples are complete at v8 (details below the table). |
| 2 | "OR unsupported" wording | **Partly** | City lists are now correct (`planner/prompt.go:15`, `:50`). But `:15` also gives "makyaj ya da parfüm" as a one-condition list, while `:19` and `scc-backend/dsl/rule/rule.go:52` allow one category per event. See N1. |
| 3 | Test phrase pasted into the prompt | **Partly** | The "dün ziyaret edip sepete eklemeyen" phrase is gone (`planner/prompt.go:44`). The new examples at `:15` again mirror the new case `R-ONE-FIELD-LIST` in `tests/eval/cases.json`. The v8 journal exists and matches the README: 29/30 (`scc-docs/journal/eval-plan-v8.md`, `README.md:112-114`). It is a single run. |
| 4 | Eval grades only status and total | **Not fixed**, now disclosed | `tests/eval/eval_test.go:104`; admitted at `README.md:112-114`. 17 of 30 cases have no total. Model is hardcoded (`:67`) and the zone is UTC, not the production zone (`:69`). |
| 5 | Feedback vs rule cross-check | **Not fixed** | `planning/attempt.go:209-219` passes feedback through untouched. The only consumer is the unmapped warning at `campaign/service.go:320`. |
| 6 | Progress before first token | **Unchanged** | The client shows "Writing the SMS" and a pulsing cursor at click (`scc-client/src/components/CampaignPanel.vue:57`, `:420`); this predates evaluation 3. The server sends nothing before the first delta (`api/campaign.go:96-109`), and only total seconds are measured (`planner/measured.go:51`). v8 message calls took 5.6–8.8 s. |
| 7 | Tokens, cost, caching, adapter test | **Not fixed** | `planner/claude.go:66-78` never reads usage; `planner/measured.go:21` records only `answer_chars`. No cache control at `claude.go:27`. `NewClaude` is used only in `main.go:90` and the paid eval. |
| 8 | Options request skips the guard | **Fixed**, untested | `campaign/options.go:41-44`, mapped to 422 at `api/handlers.go:117-119`. No test references `RefusedRequestError`. |
| 9 | Silent recording failures | **Fixed** (log only) | `planner/recording.go:72-86`. The service still appends to the tracked file (`docker-compose.yml:91`, `docker-compose.prod.yml:10`); three lines were appended at 17:23Z while I was reading. |
| 10 | Test over committed recordings | **Fixed** | `tests/examples_test.go:37-92` runs all five examples through plan, every clarify answer, generate and the four option buttons. It asserts no error and `AudienceReady` (`:58`) only. It fails hard without `AI_RECORDINGS_DIR` (`:40`). |
| 11 | One option fails the attempt; calls per unit | **Unchanged** | An invalid rule drops the option (`planning/attempt.go:334-338`); an API or DB error still fails the whole attempt (`:341`, `:345`). Worst case is 2 reads + 20 options × 2 tries + 1 restate = 43 calls, or 129 HTTP requests with SDK retries (`planner/claude.go:20`). |
| 12 | `recover` on the planning goroutine | **Partly** | Added at `planning/attempt.go:90-94`, but it does not cover the inner goroutines and strands the brief. See N2. |
| 13 | Guard denylist | **Not fixed** | `guard/guard.go` has no diff. See N3 for misses and false positives. |
| 14 | Empty first name gives "Merhaba ," | **Not fixed** | `campaign/text.go:247-257`: `NameForms("")` returns `[""]`. The diff only added `Plain()`. |
| 15 | Email-only campaign gets an AI SMS | **Not fixed** | `Generate` never passes channels (`campaign/service.go:168-169`); `planner/message.go:46` requires all three texts. `Check` runs every spec (`campaign/text.go:212`), so an SMS problem can block an email-only approval. |
| 16 | Budget counts attempts | **Not fixed** | One `Spend` per attempt, generation or options request (`budget/budget.go:36`, `planning/attempt.go:109-110`, `campaign/service.go:163`, `campaign/options.go:64`). |

**Item 1 detail.** I ported `replayKey` and the first-answer-wins load to Python and ran it over HEAD's 961 lines. Every call the five examples need exists at v8: read, rule, message and all four option requests. The "Sadık" example now has all three clarify branches recorded (option rule, second read, restate, message, four options); evaluation 3 had only the first.

The remaining weakness is that the version is a hand-typed constant. An edit without a bump would replay stale answers and `examples_test` would still pass.

### (b) New findings

| Sev | Where | Finding | Why it matters at scale |
|---|---|---|---|
| **Medium** | `planner/prompt.go:15` vs `:19`; `cases.json` `R-ONE-FIELD-LIST`; `README.md:112-114` | **N1.** The fix for "OR is unsupported" over-corrected: the prompt now says two categories are one list, which the DSL cannot express. The eval case wants `ready`, which is unreachable. The model's clarify answer (recording line 906) is correct, yet the README presents it as a model shortfall. | Prompt, schema and eval disagree about the language. With millions of briefs, the model either asks needless questions or picks one category silently, and the eval cannot tell which. |
| **Medium** | `planning/attempt.go:90-94`, `:142`, `:329`; `planning/service.go:218` | **N2.** `recover` covers only the outer goroutine. Option rules run in `errgroup` goroutines and restate in its own; a panic there still kills the process (x/sync v0.25.0 does not catch panics). When the recover does fire, no `Failed` is recorded, so the brief stays "planning" and `Replan` refuses it until a restart. | One bad brief can take down every tenant's planning, or leave a marketer polling forever. |
| **Low-Med** | `campaign/options.go:42`; `guard/guard.go:25,32,33` | **N3.** The brief denylist now screens rewrite requests and refuses ordinary ones, such as "forget the rules of formal writing" or "Remove the customers' first names from the SMS". Legitimate briefs are also blocked ("Kayıt olan yeni üyelere profilini güncelle hatırlatması", "SMS izni olmayanlar dahil değil…"), while "Onay vermemiş olanlar dahil" and "[owner]sı olmayanlara da gönder" still pass. | False refusals in the editor with no override, and the consent-bypass misses still rely on the model. Result from a Python port of the regexes, not the Go code. |
| **Low** | `planner/replay.go:50-52`; `docker-compose.yml:91` | **N4.** First answer wins and the file is append-only, so a bad first answer under a version is pinned until someone deletes lines by hand. 760 of 961 lines (v5–v7) are now loaded but unreachable. | Fixtures and audit log are the same writable, unredacted, tracked file. |
| **Low** | `planner/replay.go:115-133` | **N5.** `ReplayFirst` falls back to the live model on any replay error, not only `ErrNotRecorded`. A cancelled replay stream re-emits text from the live model. | Owner tool only (`AI_FILL_RECORDINGS`), but it is wired into the default compose file. |
| **Low** | `planner/claude.go:26`, `:74-76`; `campaign/service.go:140` | **N6.** Any stop reason other than `end_turn` (max_tokens, refusal) becomes one generic "unusable" retry with the same prompt and the same 8000-token limit. Generation is detached from the client (`WithoutCancel`, 2 minutes), so a closed tab still pays for the call. | Deliberate, but it means unmetered spend and identical retries. |

### (c) Strengths to credit

- **Structured outputs with a schema per call**: the rule schema is built from the tenant's live catalog as enums (`planner/planner.go:58-60`, `planner/claude.go:28-31`).
- **Strict decoders**: unknown fields, trailing data and oversize text are refused, with caps on free text (`planner/decode.go:21-25`, `:42-52`).
- **One bounded repair round** for reads, rules and messages, with the DSL's own problems sent back (`planning/attempt.go:237`, `:281`, `:297`; `campaign/service.go:171-184`).
- **Retries and limits**: the SDK retries 429/5xx twice (`planner/claude.go:20`); option calls are capped at three in parallel (`planning/attempt.go:311`); attempts time out at two minutes.
- **Injection hygiene**: brief and request delimiters are neutralised (`planner/prompt.go:84-87`, `:119`, `:127`), and CRM vocabulary is filtered before it reaches the prompt (`crm/crm.go` `vocabulary()`, D42).
- **Clean port and decorators**: Recording, Measured, Replay and ReplayFirst sit behind one `Model` interface, and replay uses the same decode path.
- **Honest eval reporting**: the README states the 29/30 result and what the eval does not grade.

### (d) Suggested score: 22 / 25 (evaluation 3: 21)

The replay and versioning weakness is properly closed and now guarded by a test over the committed recordings, with every example branch recorded. The options guard, recording logs and catalog filtering also landed. One point only, because the fixes to items 2 and 12 are half-right (N1, N2). The deeper gaps are untouched for a third round: the eval is status-only, nothing checks the rule against the reading, and there is no token accounting or adapter test.

### (e) Interview questions

1. **"`R-ONE-FIELD-LIST` fails at v8. Is the model wrong or the test?"** A strong answer reads `rule.go` and sees an event takes one category, so the model is right and both `prompt.go:15` and the case are wrong. It then chooses between extending the DSL (category `in`) and fixing the prompt and expectation, and says the eval should grade rule conditions.
2. **"What happens to a brief when planning panics inside option counting?"** A strong answer knows `recover` is per goroutine and that errgroup does not catch panics. It proposes recovering inside `g.Go` and recording `Failed`, so the brief becomes retryable rather than stuck.
3. **"How would you stop the version constant drifting from the prompt again, and what does one clarify attempt cost?"** A strong answer derives the version from a hash of prompts and schemas, and separates reviewed fixtures from the runtime audit log. It reads `usage` from the API response, budgets tokens rather than attempts, and can quote the 43-call (129-request) worst case.

### (f) Not verified

- Whether `TestTheExamplesRunWithoutAKey` actually passes: it needs the DSL and Postgres to accept the recorded rules. I checked key presence and approximate message limits only.
- Guard behaviour in Go: the results in N3 come from a Python port of the regexes.
- Live behaviour: time to first token, real refusal and max_tokens handling, and what the UI shows during the wait (read from code only).
- That `claude-haiku-5-5` is a current model id: all 961 recordings carry it, but I did not call the API.
- The three lines appended at 17:23Z came from someone else's live call, not from me; they duplicate existing keys and do not affect replay.
