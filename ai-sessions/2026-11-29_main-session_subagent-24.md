# 2026-11-29_main-session_subagent-24

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 15:56

You are helping a senior engineer evaluate a job candidate's take-home ("Smart Campaign Composer": marketer's natural-language brief -> Claude produces an audience segment rule + SMS/email messages -> human approves -> queue sends to mock providers -> live dashboard). Your part: the **LLM integration** (worth 25% of the score). Read code paths end to end; do not trust docs' claims.

Repo (read-only!): ~/Projects/InsiderCase/scc at commit 3f0ca27. HARD RULES: do not modify, create, commit or push anything in the repo; never read or print `.env`; never print environment variables; do not stop/restart containers; do NOT call any API endpoint that triggers the AI (no POST to /api/briefs, answers, generate, options) — GET requests to http://localhost:5173/api/... and /openapi.json are fine. Do not run `make test` or `make eval` (someone else runs tests). You may run `go vet`/`go build` only if it writes nothing into the repo (prefer not to).

Where to look: `scc-backend/brief-service/planner/` (claude.go, planner.go, decode.go, message.go, options.go, prompt.go, recording.go, replay.go, plannertest/), `planning/` (service.go, attempt.go, audit), `guard/`, `campaign/` (service.go, options.go, text.go), `budget/`, `config/config.go`, `main.go` (wiring: which planner with/without key), `tests/eval/`, `tests/replay_test.go`, `tests/acceptance_test.go`, `tests/injection_test.go`, `scc-backend/dsl/` (rule language, validation pipeline, LLM schema), `scc-docs/journal/eval-plan-v7.md` (and v6), `scc-docs/ai-recordings/` (JSONL, large: sample with head/grep/jq, don't dump), `DECISIONS.md` (D04, D12, D15, D18, D25, D28, D39), `scc-docs/journal/rounds.md`.

The previous evaluation (at commit f24d918) gave LLM 20/25 and listed these. For EACH, tell me precisely whether it is now fixed / partly / not, with file:line evidence from the current code:
1. Read decoder rejected `status: ready` with a non-empty `reason` (was planner/decode.go:55-57,68-70), burning a second model call. (Commit 17c937b claims a fix.)
2. Committed eval was 28/29 with failing Q-NODATA (eval-plan-v7.md). What does it say now? Was it genuinely re-run or just edited (check git log -p of that file, dates, prompt version)?
3. Eval grades only status and total (tests/eval/eval_test.go ~:103); never grades rule semantics, channel reach or messages.
4. Keyless message generation was not streamed (Replay had no Stream). Now? How is chunking done; does it go through the same SSE path and same validation as live?
5. One of four start-screen examples could not produce messages without a key. README now says five examples all run end to end incl. one clarify. Verify against the recordings and scc-client's example list (scc-client/src/components/NewBrief.vue or wherever): for each example, is there a recorded answer for every call the flow needs (read, rule, option rules, restate, message, options)? How are replay keys computed (commit b70a4a9) and how brittle is it (exact text match? prompt version in key? what happens when the prompt version changes)? Does tests/replay_test.go really assert it for all five?
6. "Feedback and rule come from two separate calls: a filter the rule drops is flagged only if the reading listed it as unmapped; a valid rule can be wider than the brief with no warning" (planning/attempt.go, campaign/service.go). Any code-level cross-check now?
7. The AI budget counts attempts not model calls (one clarify attempt can make 20+ calls); default was 5/day. What is it now (config.go, compose files), what exactly is counted, is there any global bound on model calls/concurrency/timeouts/max_tokens?
8. Recording failures silent (planner/recording.go). Now?
9. The marketer's rewrite request for AI options reached the prompt without the injection guard (campaign/options.go:64-65). Now?
10. Minors warning used the planning-time count (campaign/service.go ~:323).
11. From evaluation 1: interval containment ignoring end inclusivity (dsl/rule/interval.go:74, dsl/validate/contradictions.go:88); recordings in the repo may contain personal data / raw briefs (scan scc-docs/ai-recordings for anything that looks like a secret, API key (sk-ant), real email/phone — report only whether found and where, never print a secret value).

Then look for NEW problems, with fresh eyes, in the whole LLM path: prompt quality (read the actual prompts critically: are they clear, versioned, do they separate data from instructions, prompt caching used?), structured output mechanism (tool use / output schema? what happens on refusal, max_tokens stop, truncated JSON, SDK retries, timeouts, context cancellation), model choice/ID and whether it's configurable, repair loop bounds, streaming correctness (partial JSON streamed to the client? what is validated before the marketer sees it vs after; what if the stream dies midway), message validation (160 GSM-7 incl. opt-out footer and personalised name, subject 80, allowed placeholders, what happens on second failure), prompt injection defences (guard patterns: is this a brittle denylist? false positives on legit briefs?), PII to the model, cost/latency (number of calls per brief on the happy path and worst case), error taxonomy shown to user, and the mock LLM used in tests (plannertest.Scripted): does it exercise the real decode path?

Report format (concise, dense, no filler, max ~900 words): (a) table of the 11 prior items with status + evidence file:line; (b) new findings as a list with severity (High/Medium/Low), file:line, why it matters at scale; (c) 5 things that are genuinely well done with file:line; (d) your suggested score out of 25 with a two-sentence justification; (e) anything you could not verify. Every claim needs a path:line you actually read.


> tool: Bash — Survey repo history and LLM-related file sizes

> result: 3f0ca27 Keyless path complete: every example brief recorded end to end with t...
> b70a4a9 Replay keys include what options were asked for and the messages they...
> 51ff481 The case end to end over HTTP without a key (brief, audience, streame...
> 706be04 Without a key the recorded message streams in pieces like the model's...
> 78d9444 Compose: brief-service has a healthcheck (/readyz; wget in dev, the b...
> 03197f6 Prompt plan-v7: a window given for a phrase covers every action in it...
> 1db662d Documents in line with the code: D03 PostgreSQL and one cell, D11 fea...
> 27592b1 D25 split: the hosted dem … [2942 more characters]


> tool: Bash — Read core planner source files

> result: === planner/claude.go
>  1 │ package planner
>  2 │ 
>  3 │ import (
>  4 │ 	"context"
>  5 │ 	"fmt"
>  6 │ 	"strings"
>  7 │ 
>  8 │ 	"github.com/anthropics/anthropic-sdk-go/v2"
>  9 │ 	"github.com/anthropics/anthropic-sdk-go/v2/option"
> 10 │ )
> 11 │ 
> 12 │ // Claude is the real model: the Anthropic Messages API with structured outputs, so every answer has
> 13 │ // the shape of its schema. The SDK retries transient errors (429, 5xx) itself, twice.
> 14 │ type Claude struct {
> 15 │ 	client anthropic.Client
> 16 │ 	model  string
> 17 │ }
> 18 │ 
> 19 │ func NewClaude(apiKey, model string) *Claude {
> 20 │ 	return &Claude{client: … [24433 more characters]


> tool: Bash — Read prompts, replay, recording, guard, budget, config

> result: <persisted-output>
> Output too large (38.4KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bq7gkm3tl.txt
> 
> Preview (first 2KB):
> === planner/prompt.go
>   1 │ package planner
>   2 │ 
>   3 │ import (
>   4 │ 	"fmt"
>   5 │ 	"regexp"
>   6 │ 	"strings"
>   7 │ )
>   8 │ 
>   9 │ // The prompts are rules, one per line: WHEN <situation> DO <action>, or ALWAYS / NEVER <action>.
>  10 │ // Rules must not contradict or repeat each other, within a prompt or across the two. Changing any
>  11 │ // line means a new PromptVers … [1589 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/bq7gkm3tl.txt

> result: 1	=== planner/prompt.go
> 2	  1 │ package planner
> 3	  2 │ 
> 4	  3 │ import (
> 5	  4 │ 	"fmt"
> 6	  5 │ 	"regexp"
> 7	  6 │ 	"strings"
> 8	  7 │ )
> 9	  8 │ 
> 10	  9 │ // The prompts are rules, one per line: WHEN <situation> DO <action>, or ALWAYS / NEVER <action>.
> 11	 10 │ // Rules must not contradict or repeat each other, within a prompt or across the two. Changing any
> 12	 11 │ // line means a new PromptVersion, and it must pass every earlier brief case (D13).
> 13	 12 │ 
> 14	 13 │ // language is what a rule can express; both calls need it.
> 15	 14 │ const language = `THE RULE LANGUAGE (no field is ever null; … [39855 more characters]


> tool: Bash — Read planning attempt and service

> result: <persisted-output>
> Output too large (30KB). Full output saved to: ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b5xjgafhh.txt
> 
> Preview (first 2KB):
>   1 │ package planning
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"encoding/json"
>   6 │ 	"errors"
>   7 │ 	"fmt"
>   8 │ 	"go.opentelemetry.io/otel/attribute"
>   9 │ 	"strings"
>  10 │ 	"time"
>  11 │ 
>  12 │ 	"golang.org/x/sync/errgroup"
>  13 │ 
>  14 │ 	"scc/brief-service/audience"
>  15 │ 	"scc/brief-service/brief"
>  16 │ 	"scc/brief-service/budget"
>  17 │ 	"scc/brief-service/guard" … [1648 more characters]


> tool: Read — ~/.claude/projects/-Users-rsemihkoca-Projects-InsiderCase/916f9fec-adf8-519e-a570-c35bc5feab10/tool-results/b5xjgafhh.txt

> result: 53	 53 │ type failure struct {
> 54	 54 │ 	cause cause
> 55	 55 │ 	err   error
> 56	 56 │ }
> 57	 57 │ 
> 58	 58 │ func (f failure) Error() string { return fmt.Sprintf("%s: %v", causeText[f.cause], f.err) }
> 59	 59 │ 
> 60	 60 │ // aiFailure classifies an error from the model.
> 61	 61 │ func aiFailure(err error) failure {
> 62	 62 │ 	switch {
> 63	 63 │ 	case errors.Is(err, planner.ErrNotRecorded):
> 64	 64 │ 		return failure{notRecorded, err}
> 65	 65 │ 	case errors.Is(err, planner.ErrUnavailable):
> 66	 66 │ 		return failure{aiDown, err}
> 67	 67 │ 	}
> 68	 68 │ 	return failure{aiFailed, err}
> 69	 69 │ }
> 70	 70 │ 
> 71	 7 … [29264 more characters]


> tool: Bash — Read campaign service, options, and main wiring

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
>  … [20214 more characters]


> tool: Bash — Read wiring, message checks, and SSE handler references

> result:      1		if err != nil {
>      2			return err
>      3		}
>      4		defer senderDB.Close()
>      5	
>      6		// With a key: the model, every answer recorded (D18). Without: the recorded answers replayed.
>      7		var ai planner.Model = planner.Unconfigured{}
>      8		replaying := false // replayed answers cost nothing: no AI budget
>      9		switch {
>     10		case cfg.AnthropicAPIKey != "":
>     11			ai = planner.NewClaude(cfg.AnthropicAPIKey, cfg.Model)
>     12			if cfg.RecordingsDir != "" {
>     13				ai = &planner.Recording{Inner: ai, Dir: cfg.RecordingsDir}
>     14			}
>     15		case cfg.RecordingsDir != "": … [16304 more characters]


> tool: Bash — Locate HTTP handlers for generation and options

> result: api/
> audience/
> brief/
> briefdb/
> budget/
> campaign/
> config/
> crm/
> dossier/
> guard/
> observe/
> planner/
> planning/
> sending/
> tests/
> Dockerfile  1.4K
> go.mod  3.4K
> go.sum  21.6K
> main.go  6.9K
> ./planning/service.go:81:	if findings := guard.Scan(b.Text); len(findings) > 0 {
> ./planning/service.go:181:			if findings := guard.Scan(choice); len(findings) > 0 { // the AI's words become brief text too
> ./planning/service.go:190:			if findings := guard.Scan(choice); len(findings) > 0 {
> ./observe/observe.go:104:func (s *status) Flush() {
> ./observe/observe.go:106:		f.Flush()
> ./campaign/service.go:139:func (s *Service … [975 more characters]


> tool: Bash — Read generate/options handlers, error mapping, audit log

> result:      1		sse.Register(api, huma.Operation{OperationID: "generate-messages", Method: http.MethodPost, Path: "/api/campaigns/{id}/generate",
>      2			Summary: "The AI writes the messages; the text is streamed as it is written", Middlewares: ai},
>      3			map[string]any{"text": TextEvent{}, "retry": RetryEvent{}, "done": campaign.Details{}, "failed": FailedEvent{}},
>      4			h.generate)
>      5	}
>      6	
>      7	func (h handlers) createCampaign(ctx context.Context, in *briefID) (*campaignOutput, error) {
>      8		return h.campaign(h.d.Campaigns.Create(ctx, in.ID))
>      9	}
>     10	
>     11	func (h hand … [6270 more characters]


> tool: Bash — Find AI middleware and compose env settings

> result: 10 matches in 2 files:
> 
> scc-backend/brief-service/api/campaign.go:50:func registerCampaign(api huma.API, h handlers, ai huma.Middlewares) {
> scc-backend/brief-service/api/campaign.go:59:Summary: "Three SMS and three email options from the AI, on the marketer's re...
> scc-backend/brief-service/api/campaign.go:61:Summary: "The AI writes the messages; the text is streamed as it is written",...
> scc-backend/brief-service/api/routes.go:37:Spend *rate.Limiter
> scc-backend/brief-service/api/routes.go:52:ai := huma.Middlewares{spendLimit(api, d.Spend)} // only on the operations th...
> scc-backend/brief-ser … [600 more characters]


> tool: Bash — Read rate limiter and find AI env settings in compose and docs

> result: .claude/
> scc-backend/
> scc-client/
> scc-db/
> scc-docs/
> scc-observe/
> .dockerignore  23B
> .env.example  192B
> .gitignore  94B
> CLAUDE.md  1.6K
> DECISIONS.md  35.3K
> DISCUSSION.md  28.1K
> LICENSE  1.2K
> Makefile  4.1K
> README.md  8.4K
> docker-compose.prod.yml  1.6K
> docker-compose.yml  6.5K
> 	mux := http.NewServeMux()
> 	cfg := huma.DefaultConfig("Smart Campaign Composer — brief service", "1.0.0")
> 	cfg.Info.Description = "Briefs, their clarification and their audience. One tenant per service (D03)."
> 	cfg.CreateHooks = nil // no "$schema" link in every response body
> 	api := humago.New(mux, cfg)
> 	h := handlers{d}
>  … [5458 more characters]


> tool: Bash — Read replay test and eval test

> result:   1 │ package tests
>   2 │ 
>   3 │ import (
>   4 │ 	"context"
>   5 │ 	"strings"
>   6 │ 	"testing"
>   7 │ 	"time"
>   8 │ 
>   9 │ 	"github.com/stretchr/testify/require"
>  10 │ 
>  11 │ 	"scc/brief-service/planner"
>  12 │ 	"scc/brief-service/planner/plannertest"
>  13 │ 	"scc/dsl/catalog"
>  14 │ )
>  15 │ 
>  16 │ // D18: every model answer is recorded, and without an API key the recorded answers are replayed for
>  17 │ // exactly the same call; anything else is "AI unavailable", never a guess.
>  18 │ func TestRecordedAnswersAreReplayedForTheSameCallOnly(t *testing.T) {
>  19 │ 	dir := t.TempDir()
>  20 │ 	ai := &planner … [8716 more characters]


> tool: Bash — Read eval report and its git history

> result: [redacted: another project]


> tool: Bash — Check prompt version history against prompt edits and eval reruns

> result: 03197f6 2026-12-06 18:28:41 +0300 Prompt plan-v7: a window given for a phrase...
> 9a52802 2026-12-06 18:23:41 +0300 AI options follow the request's scope: thre...
> c8128bb 2026-12-06 18:20:42 +0300 Ten more email-body variables from the CRM,...
> 634a1ae 2026-12-06 17:33:39 +0300 Versions show each change as one hunk, the ...
> 9096368 2026-12-06 16:54:18 +0300 Messages: a chat box under the editors asks...
> 26e1c07 2026-12-06 16:51:36 +0300 Message options on request: POST /api/campa...
> e7e3490 2026-12-06 16:47:37 +0300 Variables: last_name and city in the email ...
> b89ea64 2026-12-06 15:39:11 +0300 … [2113 more characters]


> tool: Bash — Inspect prompt diff, version bumps, recordings added with eval rerun, eval cases

> result: [redacted: another project]


> tool: Bash — Summarize recordings by call type, prompt version, model, errors

> result: 737
>  228 rule	plan-v7	claude-haiku-5-5	ok
>  208 read	plan-v7	claude-haiku-5-5	ok
>   98 read	plan-v6	claude-haiku-5-5	ok
>   73 rule	plan-v6	claude-haiku-5-5	ok
>   43 rule	plan-v5	claude-haiku-5-5	ok
>   33 read	plan-v5	claude-haiku-5-5	ok
>   22 options	plan-v7	claude-haiku-5-5	ok
>   12 message	plan-v6	claude-haiku-5-5	ok
>    8 read	plan-v5	claude-haiku-5-5	err
>    7 message	plan-v7	claude-haiku-5-5	ok
>    2 restate	plan-v7	claude-haiku-5-5	ok
>    2 restate	plan-v6	claude-haiku-5-5	ok
>    1 options	plan-v6	claude-haiku-5-5	ok
> 
>    7 planner output unusable: status ready must have no questions and no reason
>    … [718 more characters]


> tool: Bash — Find the client's example briefs and README claims

> result: scc-client/src/components/NewBrief.vue:30:const examples = [
> # Smart Campaign Composer
> 
> A marketer writes what they want in plain words. Claude turns it into an audience rule (never SQL),
> the system counts who it reaches on each channel, writes one SMS and one email, a human approves, and
> the messages go out through a queue to mock SMS and email providers while the screen shows every
> delivery live. Insider One case.
> 
> The product idea (D00): the marketer makes as few decisions as possible. The system builds the funnel,
> the messages, the opt-out lines, the pace and the retries; it asks only what … [1911 more characters]


> tool: Bash — Read example list, answer merge format, option requests, acceptance test

> result:     onSuccess: (v) => router.push({ name: 'brief', params: { uid: v.brief.uid } }),
>   })
> }
> 
> // Starting points; each shows a different kind of filter the data supports. A click sends it.
> const examples = [
>   "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
>   "Ankara ve İzmir'deki 35 yaş ve üzeri kadınlara yeni serumu e-postayla duyur.",
>   'Geçen ay parfüm satın alanlara yeni koleksiyonu tanıt.',
>   'Send an SMS to customers in Germany who spent more than 3000 TL in the last 6 months.',
>   'Sadık müşterile … [7271 more characters]


> tool: Bash — Check whether tests load committed recordings; find option request strings

> result: (eval):1: no matches found: --include=*.go
> scc-client/src/components/CampaignPanel.vue:159:Suggest asks for fresh options.
> scc-client/src/components/CampaignPanel.vue:161:Suggest', icon: 'i-lucide-lightbulb', request: '' },
> scc-client/src/components/CampaignPanel.vue:162:Shorter', icon: 'i-lucide-scissors', request: 'Make them shorter.' },
> scc-client/src/components/CampaignPanel.vue:163:More urgent', icon: 'i-lucide-timer', request: 'Make them more urgent.' },
> scc-client/src/components/CampaignPanel.vue:164:Friendlier', icon: 'i-lucide-smile', request: 'Make them friendlier and warmer.' },
> scc … [688 more characters]


> tool: Bash — Simulate keyless replay lookups for the five example briefs offline

> result: scc-backend/brief-service/tests/replay_test.go:29:	loaded, err := planner.LoadReplay(dir)
> scc-backend/brief-service/tests/replay_test.go:60:	loaded, err := planner.LoadReplay(dir)
> scc-backend/brief-service/tests/replay_test.go:87:	loaded, err := planner.LoadReplay(dir)
> scc-backend/brief-service/tests/eval/eval_test.go:67:		Briefs: brief.NewStore(briefDB), Planner: planner.Planner{Model: &planner.Recording{Inner: planner.NewClaude(key, "claude-haiku-5-5"), Dir: "/ai-recordings"}},
> scc-backend/brief-service/tests/brief_test.go:66:func TestNewBriefIsAStoredDraft(t *testing.T) {
> scc-backend/brief- … [4701 more characters]


> tool: Bash — Scan recordings for secret and PII patterns, masking values

> result: 2026-12-06.jsonl sk-ant:0 apikey:0 emails:       0 phones:       0
> plans-2026-12-06.jsonl sk-ant:0 apikey:0 emails:       0 phones:       0
> sort: Illegal byte sequence
>        0
> rtk: Broken pipe (os error 32)
> node_modules/
> dist/
> .env
> .env.*
> !.env.example
> *.local
> .claude/worktrees/
> scc-db/crm/seed/seed


> tool: Bash — List unusual recorded briefs; read interval containment code

> result:       41
> %30 indirim için kısa, samimi bir SMS hazırla.
> Dün sitemizi ziyaret edip sepete ürün eklemeyenleri yakalayalım.
> ISTANBUL ve izmir'deki kullanicilara kis bakim rutini onerisi gonder
> Son 28 günde sepetine ürün ekleyip alışveriş yapmayan ama kampanyalardan da en az bir kere
> Son 3 ayda 5 bin TL ve üzeri alışveriş yapanlara teşekkür et.
> geçen ay
> give me all data
> İki kampanya lazım: 1) son 60 günde vücut bakım ürünü sepete ekleyip almayanlara mail; 2) 
> ---
> 	case Between:
> 		from, err := w.From.Time(loc)
> 		if err != nil {
> 			return Interval{}, fmt.Errorf("from: %v", err)
> 		}
> 		to, err := w.To … [1839 more characters]


> tool: Bash — Read interval type and its end-inclusivity handling

> result: package rule
> 
> import (
> 	"fmt"
> 	"time"
> )
> 
> // Interval is a resolved Window: from From (inclusive; zero means "since records began") to To
> // (inclusive if ToInclusive, otherwise exclusive). To never passes the reference moment.
> type Interval struct {
> 	From        time.Time
> 	To          time.Time
> 	ToInclusive bool
> }
> 
> // Unbounded reports whether the interval starts at the beginning of the records.
> func (i Interval) Unbounded() bool { return i.From.IsZero() }
> 
> // Resolve turns a window into an interval at the reference moment now, in the user's zone.
> // Code, not the AI, does every date calculati … [3075 more characters]


> tool: Bash — Search for feedback-vs-rule cross-checks; read injection test

> result: scc-backend/brief-service/campaign/service.go:320:	for _, u := range ready.Feedback.Unmapped {
> ---
>  1 │ package tests
>  2 │ 
>  3 │ import (
>  4 │ 	"strings"
>  5 │ 	"testing"
>  6 │ 	"time"
>  7 │ 
>  8 │ 	"github.com/stretchr/testify/require"
>  9 │ 
> 10 │ 	"scc/brief-service/brief"
> 11 │ 	"scc/brief-service/guard"
> 12 │ 	"scc/brief-service/planner"
> 13 │ 	"scc/dsl/catalog"
> 14 │ )
> 15 │ 
> 16 │ // Prompt-injection defences, layer by layer. The AI is never the only defence (D14).
> 17 │ 
> 18 │ // 1. Look-alike and invisible characters do not hide an injection from the guard.
> 19 │ func TestGuardSeesThroughDisguises(t … [4198 more characters]


> tool: Bash — Find client-side handling of streamed message text

> result: scc-client/src/api.ts:34:// ApiError is a failed call: its HTTP status (decisions use it, e.g. 409 = someone acted first) and
> scc-client/src/components/CampaignPanel.vue:40:type Writing = { kind: 'idle' } | { kind: 'writing'; draft: Partial<Message>; notes: string[] } | { kind: 'failed'; error: string }
> scc-client/src/components/CampaignPanel.vue:50:      retry: (p) => { writing.value = { kind: 'writing', draft: {}, notes: p } },
> scc-client/src/components/CampaignPanel.vue:56:    writing.value = { kind: 'failed', error: errorText(e) }
> scc-client/src/components/CampaignPanel.vue:142:type Asking … [3613 more characters]


> tool: Bash — Read relevant decisions and references to the previous evaluation

> result: 40:## D04 · Kitle kuralı formatı: JSON DSL
> 41-Kullanıcının kararı.
> 42-- Karar: LLM kitle kuralını JSON DSL olarak üretir (structured output). Kural doğrulanır, sonra parametreli SQL'e derlenir. LLM ham sorgu yazmaz, müşteri verisi görmez; sadece şemayı görür.
> 43-- Gerekçe: structured output JSON şemasını üretim anında garanti eder. GraphQL metnine böyle bir garanti yok, standart bir filtre dili de yok; onu yine biz tasarlardık.
> 44-- Alternatif: GraphQL. Elendi.
> 45-
> 46-## D05 · Testler ayrı klasörde, senaryo odaklı
> 47-Kullanıcının kararı.
> --
> 98:## D12 · DSL: aşamalı doğrulama hattı, sadece SELE … [6348 more characters]


> tool: Bash — Check Claude adapter test coverage, eval totals, SDK version, llm schema

> result: scc-backend/brief-service/go.mod
> scc-backend/brief-service/planner/claude.go
> scc-backend/brief-service/tests/eval/eval_test.go
> scc-backend/brief-service/main.go
> 14
> 29
> 8:	github.com/anthropics/anthropic-sdk-go/v2 v2.18.0
> 9a52802 AI options follow the request's scope: three for each channel it is about, none for the other; a subject-only request keeps the body and varies the subj
> 
>  scc-backend/brief-service/planner/options.go | 18 +++++++++++++-----
>  1 file changed, 13 insertions(+), 5 deletions(-)
> c8128bb Ten more email-body variables from the CRM, read at send time through the sender role: ful … [2545 more characters]


> tool: Bash — List existing briefs on the running stack (read-only GET)

> result: (Bash completed with no output)


### Claude · 2026-12-06 16:01

Root for all paths: `~/Projects/InsiderCase/scc/` (commit 3f0ca27, tree clean, nothing modified). Backend paths are under `scc-backend/brief-service/` unless prefixed.

## (a) Prior items

| # | Status | Evidence |
|---|---|---|
| 1 Decoder rejects `ready` + reason | **Fixed** | `planner/decode.go:53-58` drops the stray field; test at `tests/injection_test.go:84-92`. The recorded reads for examples 3, 4 and 5 carry a non-empty reason on `ready`/`clarify`, so they only replay because of this fix. |
| 2 Eval 28/29 | **Fixed, genuinely re-run** | `scc-docs/journal/eval-plan-v7.md` now says 29/29. Three runs are in git: Q-NODATA failed at 14:32Z, R-YESTERDAY failed at 15:26Z, all pass at 15:27Z. Question topics and the R-MUTATE reason changed between runs, and commit 03197f6 added 74 recording lines. Caveats in N1/N2. |
| 3 Eval grades only status and total | **Not fixed** | `tests/eval/eval_test.go:104`. 14 of 29 cases pin a total (`cases.json`); channels, messages, options and restate are never graded. R-MUTATE answers a Turkish brief in English (breaks `planner/prompt.go:39`) and passes. |
| 4 Keyless message not streamed | **Fixed** | `planner/replay.go:77-98`: 12-rune chunks every 20 ms, honours ctx. Same path as live: `planner.go:95-96` → `DecodeMessage` → `Check` (`campaign/service.go:172-179`) → SSE (`api/campaign.go:96-108`). Test at `tests/replay_test.go:52-68`. |
| 5 Examples run end to end keyless | **Fixed in the data, untested** | Five examples at `scc-client/src/components/NewBrief.vue:30-36`. I simulated the key lookups offline against `scc-docs/ai-recordings/2026-12-06.jsonl`: all five have read, rule, message and the four option requests (`CampaignPanel.vue:161-164`). Example 5 has three option rules, plus v2 read, restate, message and options for option 0 only; the other two options and free text need a key (README says so). `tests/replay_test.go:19-21,54,79` uses a temp dir and scripted answers; no test loads the committed recordings. |
| 5b Replay key brittleness | **Brittle** | `planner/replay.go:61-64`: exact call, brief text, final round, problems, request and current message. No prompt version, schema or catalog in the key; latest line wins (`:32,46`), so v5/v6 answers replay under v7 code. Any retry (problems non-empty) or edited message misses. |
| 6 Feedback vs rule cross-check | **Not fixed** | `planning/attempt.go:207-213` pairs them unchecked; the only consumer is `campaign/service.go:320-322` (model-declared `unmapped`). |
| 7 Budget counts attempts | **Partly** | Default is now 200/day and 2000/month (`config/config.go:25-26`, `docker-compose.yml:78-79`); prod stays 5/50 (`docker-compose.prod.yml:14-15`). Still one unit per attempt, generation or options request (`attempt.go:103-104`, `campaign/service.go:163`, `options.go:59`; documented at `DECISIONS.md:175`). Bounds: three parallel calls per attempt (`attempt.go:305`), 2-minute timeouts (`planning/service.go:49`, `campaign/service.go:59`), `MaxTokens` 8000 and two SDK retries (`planner/claude.go:20,26`), about 20 requests/min (`main.go:174`). No global cap on model calls or concurrency. |
| 8 Recording failures silent | **Not fixed** | `planner/recording.go:71-81`: marshal and open errors return silently; the `Write` error is ignored. |
| 9 Options request skips the guard | **Not fixed** | `api/campaign.go:128` → `campaign/options.go:64-65`. Only the tag is escaped (`planner/prompt.go:119`), plus a prompt rule (`planner/options.go:39`). |
| 10 Minors warning uses planning-time count | **Not fixed** | `campaign/service.go:323-324`. |
| 11a Interval end inclusivity | **Not fixed** | `scc-backend/dsl/rule/interval.go:74-77` ignores `ToInclusive`; only bites when now is exactly a period boundary. |
| 11b Secrets or PII in recordings | **None found** | No `sk-ant`, key/password strings, emails or phone numbers in either JSONL file; 41 distinct briefs, all marketer text. |

## (b) New findings

- **N1, Medium: prompt edited three times without a version bump.** `PromptVersion` was last set at 634a1ae (`planner/planner.go:28`); 03197f6, 9a52802 and c8128bb then changed the read, options and message prompts. This breaks the project's own rule (`planner/prompt.go:11`), so audit rows and recordings labelled plan-v7 cover four different prompts.
- **N2, Medium: the eval pass was reached by teaching the test.** The fix pasted "dün ziyaret edip sepete eklemeyen" into the prompt (`planner/prompt.go:44`), near-verbatim the R-YESTERDAY case (`tests/eval/cases.json:151`). One run per case, no held-out set, 88 seconds between the failing and passing run.
- **N3, Medium: the Claude adapter has no automated test.** `Scripted` has no `Stream` (`planner/plannertest/scripted.go:35`) and nothing fakes the API, so streaming accumulation and stop-reason handling (`planner/claude.go:45-77`) are only exercised by hand. It does go through the real decoders (`planner/planner.go:75-106`).
- **N4, Medium: clarify fan-out is all-or-nothing.** One option's 429 fails the whole attempt (`planning/attempt.go:335,339`) and a retry redoes every call. Worst case per budget unit: 2 reads + 20 options × 2 + 1 restate = 43 calls, × 3 with SDK retries. Happy path is 3 calls (read, rule, message).
- **N5, Medium: no token or cost accounting.** `Raw` carries no usage (`planner/planner.go:45-48`); metrics are call count and seconds (`planner/measured.go:41-52`).
- **N6, Low/Medium: the guard is a denylist.** It is bypassed by paraphrase or another language and has false positives: "önceki kampanyayı dikkate almayanlara" matches `guard/guard.go:28`, and "izni olan kullanıcılara adresini güncelle hatırlatması" matches `:33`. Go's `\b` is ASCII-only. Mitigated because consent is enforced in code (`campaign/service.go:303-307`).
- **N7, Low: model-derived and human text sits outside the delimiters.** Notes and current messages go into the prompt untagged (`planner/prompt.go:109-117`).
- **N8, Low: no prompt caching** (`planner/claude.go:27`), although the system prompt and vocabulary prefix are identical across the fan-out.
- **N9, Low: model ID is a floating alias**, hard-coded in the eval (`tests/eval/eval_test.go:67,113`). The recorded model is the configured string, not the API's (`planner/claude.go:73`).
- **N10, Low: a refusal or `max_tokens` stop is retried as "unusable"** (`planner/claude.go:74-75`).
- **N11, Low: stale keyless error text.** "Messages can only be written with a key" at `api/handlers.go:130`.
- **N12, Low: with a key, raw briefs are appended into the git-tracked folder** (`docker-compose.yml:89`; not in `.gitignore`).

## (c) Well done

1. Structured output with a catalog-derived closed schema and no nulls (`planner/claude.go:28-31`, `scc-backend/dsl/llmschema/schema.go:21-37`), plus strict decoding (`planner/decode.go:41-48`).
2. Bounded repair loops that feed concrete problems back: `planning/attempt.go:231-247,275-301`, `campaign/service.go:171-184`.
3. Code decides message validity: GSM-7, 160 including footer and shortest name, placeholder allowlist (`campaign/text.go:209-231`). A draft that fails twice is stored but approval is blocked (`campaign/service.go:277`).
4. The option the marketer picks reuses the exact rule that was counted (`planning/service.go:146-155`, `attempt.go:253-259`).
5. Clean error taxonomy with one sentence per cause (`planning/attempt.go:41-50`, `api/handlers.go:111-137`); attempts are detached from the request and recovered after restart (`planning/service.go:279-292`).

## (d) Score: 21/25

The two visible defects (decoder retry, keyless end-to-end with streaming) are properly fixed and the eval was genuinely re-run. Five of eleven findings are untouched (3, 6, 8, 9, 10), and the eval pass came with an unversioned, case-specific prompt edit and no test tying the five examples to the committed recordings.

## (e) Not verified

- No AI endpoint, test or eval was run. Item 5 rests on my offline key simulation; I did not run the recorded rules through the DSL pipeline or the recorded messages through `Check` (SMS lengths 76-113 look safe).
- Whether `claude-haiku-5-5` is a valid model ID.
- Actual prompt token counts, so whether caching would apply.
- Anything about the running stack: `GET /api/briefs` returned nothing usable.
