# 2026-11-29_main-session_subagent-27

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 15:53

You are a frontend reviewer hunting real UI/UX bugs in a take-home case project. READ-ONLY: do not edit or commit. Never read `.env`.

Repo: ~/Projects/InsiderCase/scc. Client: `scc-client` (Vue 3, Nuxt UI 4, TanStack Vue Query, CodeMirror 6 for the message editor, types generated from the backend OpenAPI in `scc-client/src/api/`). The app runs at http://localhost:5173 (API under /api). Product idea (DECISIONS.md D00): the marketer makes as few decisions as possible. Flow: New brief (chat box, examples) → Brief/Clarify (questions as option cards, zero-count options disabled) → Audience → Message (SMS and email previews side by side; double-click edits in place; Insert variable per channel into the field being edited; floating AI bar with Suggest/Shorter/More urgent/Friendlier giving options to select then Apply; autosave) → Approve (review page) → Send (start, live progress, pause/resume/stop, deliveries list with filters and infinite scroll). Sidebar: brief library with search, folders, drag-and-drop, right-click menus, an unread purple dot for briefs whose planning finished while the user was elsewhere (`src/unread.ts`, localStorage). Key files: `src/App.vue`, `src/components/*.vue` (CampaignPanel, TextEditor, SmsPreview, EmailPreview, BriefView, EditView, NewBrief, Composer, Questions, ReviewPanel, SendPanel, DeliveryList, FlowNav, BriefLibrary), `src/*.ts` (steps, brief, message, library, unread).

Hunt for bugs a marketer would hit: state that goes stale or out of sync (cache keys not invalidated, polling that never stops, watchers firing before data loads, races between autosave and AI options/Apply, editing a message after approval, double submits), broken navigation between steps (wrong step reachable, back button, deep links /b/<uuid>), lost user input, error states that show nothing or crash (failed planning, AI unavailable without a key, 422/429/409 responses), memory/interval leaks, accessibility basics (keyboard-only use of the editor, menus, dialogs), layout breaking on narrow windows, incorrect counts or labels versus the API data. Also check the TypeScript is sound where it matters (non-null assertions on possibly missing data, `as` casts hiding mismatches with the generated API types).

Verify each finding by reading the code path (and the backend handler in `scc-backend/brief-service/api/` when the contract matters). You may use curl against http://localhost:5173/api for read-only GETs. Report only verified findings: severity (high/medium/low), file:line, the concrete scenario (user steps → wrong result), and a one-line fix. Then a short list of what you checked and found sound. Under ~900 words.


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src && wc -l *.ts *.vue components/*.vue | sort -n | tail -40; ls api

> result: Exit code 1
> Σ 4814
> 16 components/FlowPage.vue
> 16 components/SendingView.vue
> 21 components/MessageView.vue
> 22 components/EditView.vue
> 25 components/ApproveView.vue
> 27 components/Working.vue
> 30 components/Venn.vue
> 30 main.ts
> 30 message.ts
> 31 components/SmsPreview.vue
> 34 components/LibraryDialogs.vue
> 37 components/PlanningProgress.vue
> 38 theme.ts
> 39 components/EmailPreview.vue
> 39 components/FlowNav.vue
> 47 unread.ts
> 49 components/Composer.vue
> 53 components/Funnel.vue
> 58 generate.ts
> 62 steps.ts
> 79 components/NewBrief.vue
> 80 brief.ts
> 83 components/AudiencePanel.vue
> 83 library.ts
> 96 components/Delive … [313 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src && cat App.vue steps.ts brief.ts message.ts unread.ts queries.ts api.ts

> result: <script setup lang="ts">
> import { computed, ref, watch } from 'vue'
> import tenantLogo from '@/assets/tenant-logo.png'
> import { useRoute } from 'vue-router'
> import type { NavigationMenuItem } from '@nuxt/ui'
> import { errorText } from '@/api'
> import { useBrief, useBriefList, useOverview } from '@/queries'
> import BriefLibrary from '@/components/BriefLibrary.vue'
> import LibraryDialogs from '@/components/LibraryDialogs.vue'
> import { useLibrary } from '@/library'
> import { briefParts } from '@/brief'
> import { useUnread } from '@/unread'
> import NewBrief from '@/components/NewBrief.vue'
> import BriefVie … [28386 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src/components && cat -n CampaignPanel.vue

> result:   1 │ <script setup lang="ts">
>   2 │ // The campaign of a brief whose audience is ready: write the messages (the AI streams them into
>   3 │ // the previews) and edit them, one row per channel: how it looks on the left, its text on the
>   4 │ // right. Every change is saved by itself a moment after typing stops. Next opens the review.
>   5 │ import { computed, nextTick, reactive, ref, toRef, watch } from 'vue'
>   6 │ import { useQueryClient } from '@tanstack/vue-query'
>   7 │ import { api, errorText, type Alternatives, type CampaignDetails, type Message } from '@/api'
>   8 │ import { generate } from … [26056 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src/components && cat -n TextEditor.vue SmsPreview.vue EmailPreview.vue MessageView.vue EditView.vue ApproveView.vue SendingView.vue FlowPage.vue

> result:   1 │ <script setup lang="ts">
>   2 │ // A plain-text editor that shows what is invisible, like a word processor: spaces as ·, line ends
>   3 │ // as ¶, and {{first_name}} as a chip. CodeMirror 6 does the editing; this only configures it.
>   4 │ import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
>   5 │ import { Compartment, EditorState } from '@codemirror/state'
>   6 │ import { defaultKeymap, history, historyKeymap } from '@codemirror/commands'
>   7 │ import {
>   8 │   Decoration, EditorView, MatchDecorator, ViewPlugin, WidgetType, highlightWhitespace, keymap,
>   9 │   type DecorationSet, ty … [17042 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src/components && cat -n ReviewPanel.vue SendPanel.vue DeliveryList.vue FlowNav.vue

> result:   1 │ <script setup lang="ts">
>   2 │ // Before approval, every step in one look: what the brief asked, who it reaches now (counted again,
>   3 │ // D19), the messages as people get them, and how sending will go; then the warnings to accept and
>   4 │ // one Approve, which freezes the messages and the recipients (D17) and opens the live sending.
>   5 │ import { computed, ref, toRef } from 'vue'
>   6 │ import { useRouter } from 'vue-router'
>   7 │ import { api, errorText, fmt, type BriefView, type CampaignDetails } from '@/api'
>   8 │ import { briefParts } from '@/brief'
>   9 │ import { useCampaignActi … [23386 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src && cat -n components/BriefView.vue components/NewBrief.vue components/Composer.vue components/Questions.vue

> result:   1 │ <script setup lang="ts">
>   2 │ import { computed } from 'vue'
>   3 │ import { api, errorText, type AnswerInput, type BriefView } from '@/api'
>   4 │ import { useBriefAction } from '@/queries'
>   5 │ import Questions from '@/components/Questions.vue'
>   6 │ import AudiencePanel from '@/components/AudiencePanel.vue'
>   7 │ import FlowPage from '@/components/FlowPage.vue'
>   8 │ import { useLibrary } from '@/library'
>   9 │ import { briefParts, diffWords, versionText, type Piece } from '@/brief'
>  10 │ import PlanningProgress from '@/components/PlanningProgress.vue'
>  11 │ 
>  12 │ const props = defin … [23844 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src && cat -n main.ts library.ts generate.ts theme.ts components/BriefLibrary.vue components/LibraryDialogs.vue

> result:  1 │ import './assets/main.css'
>  2 │ 
>  3 │ import { createApp } from 'vue'
>  4 │ import { createRouter, createWebHistory } from 'vue-router'
>  5 │ import ui from '@nuxt/ui/vue-plugin'
>  6 │ import { VueQueryPlugin } from '@tanstack/vue-query'
>  7 │ import App from '@/App.vue'
>  8 │ 
>  9 │ // Screens: a new brief (/), then one page per part of a brief's flow (steps.ts: pages). App.vue reads the route; the URL is
> 10 │ // the single source of what is open, so a refresh keeps it.
> 11 │ const empty = { render: () => null }
> 12 │ export const router = createRouter({
> 13 │   history: createWebHistory(),
> 14 │  … [20673 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src && grep -n "status" api-types.ts | head -50; grep -n "Entry: {" -A 25 api-types.ts | head -40

> result: 17 matches in 1 files:
> 
> api-types.ts:204:/** A campaign's deliveries, filtered by status and channel, newest first */
> api-types.ts:289:/** Deliveries per channel and status, counted now */
> api-types.ts:552:status: "draft" | "clarifying" | "audience_ready" | "rejected";
> api-types.ts:576:status: "draft" | "approved" | "sending" | "paused" | "completed" | "stopped";
> api-types.ts:610:status: "clarify";
> api-types.ts:663:status: "draft" | "clarifying" | "audience_ready" | "rejected";
> api-types.ts:694:* @description HTTP status code
> api-types.ts:697:status?: number;
> api-types.ts:725:status: "error";
>  … [1526 more characters]


> tool: Bash — curl -s localhost:5173/api/briefs | head -c 800; echo; ls scc-backend/brief-service/api/

> result: [{"id":100,"uid":"273d3e77-7225-4c39-9a45-f8d7f9b0bea9","text":"Sadık müşterilerimize yeni parfüm koleksiyonunu duyur.\n(Clarified: Sadık müşteri nasıl tanımlansın? → Sadık müşteri = son 12 ayda en az 3 kez satın alan kişiler (tüm kategoriler))","version":2,"status":"audience_ready","created_at":"2026-12-06T15:52:18Z","folder_id":0},{"id":99,"uid":"a0975033-6c61-450e-b5ae-83a9fa7c1c5f","text":"Send an SMS to customers in Germany who spent more than 3000 TL in the last 6 months.","version":1,"status":"audience_ready","created_at":"2026-12-06T15:52:02Z","folder_id":0},{"id":98,"uid":"3402f941-cf … [277 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-backend/brief-service/api && cat campaign.go sending.go | head -250

> result: package api
> 
> import (
> 	"context"
> 	"errors"
> 	"net/http"
> 
> 	"github.com/danielgtaylor/huma/v2"
> 	"github.com/danielgtaylor/huma/v2/sse"
> 
> 	"scc/brief-service/campaign"
> )
> 
> // The campaign endpoints: a brief's campaign, its messages (generated by the AI as a stream, or
> // edited), and its approval.
> 
> type (
> 	campaignID struct {
> 		ID int64 `path:"id" minimum:"1"`
> 	}
> 	campaignOutput struct{ Body campaign.Details }
> 	reviewOutput   struct{ Body campaign.Review }
> 	editInput      struct {
> 		ID   int64 `path:"id" minimum:"1"`
> 		Body struct {
> 			ExpectedVersion int              `json:"expected_version" minimu … [7263 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-backend/brief-service && ls campaign; grep -n "func (s \*Service) \(Edit\|Approve\|Review\|Alternatives\)" -A 40 campaign/*.go | grep -n "Err\|return\|status\|version" | head -60

> result: campaign.go  4.0K
> options.go  3.3K
> service.go  13.2K
> store.go  8.3K
> text.go  12.2K
> 8:campaign/options.go-42-		return Alternatives{}, err
> 11:campaign/options.go-45-		return Alternatives{}, fmt.Errorf("%w: an approved campaign's messages are frozen", ErrBadTransition)
> 15:campaign/options.go-49-		return Alternatives{}, err
> 19:campaign/options.go-53-		return Alternatives{}, err
> 23:campaign/options.go-57-		return Alternatives{}, err
> 27:campaign/options.go-61-			return Alternatives{}, err
> 38:campaign/options.go-72-		return Alternatives{}, err
> 47:campaign/service.go-223-			return Details{}, &InvalidE … [2468 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-backend/brief-service && sed -n 195,300p campaign/service.go; grep -n "ErrStaleVersion\|ErrBadTransition\|InvalidError\|ErrNoMessage\|429\|ErrUnacknowledged" api/handlers.go api/routes.go

> result: 	for _, p := range ps {
> 		out = append(out, p.Message)
> 	}
> 	return out
> }
> 
> func fromPlanner(m planner.Message) Message {
> 	return Message{SMS: m.SMS, EmailSubject: m.EmailSubject, EmailBody: m.EmailBody}
> }
> 
> func audienceWords(a audience.Audience) []string {
> 	words := slices.Clone(a.Conditions)
> 	if len(words) == 0 {
> 		words = []string{"every contact"}
> 	}
> 	ch := "SMS and email"
> 	if len(a.Channels) == 1 {
> 		ch = strings.ToUpper(string(a.Channels[0])) + " only"
> 	}
> 	return append(words, "channels: "+ch)
> }
> 
> // Edit stores the marketer's version of the messages. Too-long texts are allowed and become
> //  … [3639 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-backend/brief-service && sed -n 105,145p api/handlers.go; sed -n 60,100p api/routes.go

> result: 		return nil, h.fail(err)
> 	}
> 	return &viewOutput{toView(v)}, nil
> }
> 
> // fail maps domain errors to HTTP errors, in one place. Errors use RFC 9457 problem details.
> func (h handlers) fail(err error) error {
> 	if err == nil {
> 		return nil
> 	}
> 	var bad *planning.BadAnswerError
> 	var invalid *campaign.InvalidError
> 	switch {
> 	case errors.Is(err, brief.ErrInvalidText), errors.Is(err, brief.ErrFolderName), errors.As(err, &bad), errors.As(err, &invalid):
> 		return huma.Error422UnprocessableEntity(err.Error())
> 	case errors.Is(err, brief.ErrNotFound), errors.Is(err, campaign.ErrNotFound), errors.Is(err, brief … [3514 more characters]


> tool: Bash — curl -s localhost:5173/api/briefs/100/campaign | python3 -c "import json,sys; d=json.load(sys.stdin); print(json.dumps(d['specs'],ensure_ascii=False)[:1500]); print(d['campaign']); print(d['problems'])"

> result: [{"field": "sms", "max_chars": 160, "gsm_only": true, "alphabet": "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà^{}\\[~]|€\f", "fold": {"Â": "A", "Î": "I", "Û": "U", "â": "a", "ç": "c", "î": "i", "û": "u", "Ğ": "G", "ğ": "g", "İ": "I", "ı": "i", "Ş": "S", "ş": "s", "–": "-", "—": "-", "‘": "'", "’": "'", "“": "\"", "”": "\"", "…": "..."}, "counts_twice": "^{}\\[~]|€\f", "placeholders": ["first_name"], "footer": "\nRET yaz 3333'e gönder"}, {"field": "email_subject", "max_chars": 80, "gsm_only": false, "alphabet … [902 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-backend/brief-service && sed -n 30,80p campaign/options.go

> result: 	Body     string   `json:"body"`
> 	Problems []string `json:"problems"`
> }
> 
> // Alternatives asks the AI for options that follow request ("" asks for fresh ones).
> func (s *Service) Alternatives(ctx context.Context, id int64, request string) (alt Alternatives, err error) {
> 	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), genTimeout)
> 	defer cancel()
> 	ctx, span := observe.Start(ctx, observe.OpGenerate, attribute.Int64("campaign_id", id), attribute.Bool("options", true))
> 	defer func() { observe.End(span, err) }()
> 	c, err := s.Store.Get(ctx, id)
> 	if err != nil {
> 		return Alternatives{},  … [1432 more characters]


> tool: Bash — curl -s localhost:5173/api/overview; echo; curl -s -o /dev/null -w "%{http_code} %{time_total}\n" localhost:5173/api/b/00000000-0000-0000-0000-000000000000; grep -rn "keydown\|tabindex\|@keyup" scc-client/src/components/*.vue | grep -v TextEditor | head

> result: {"tenant":{"id":"loreal","name":"L'Oréal","sector":"cosmetics","currency":"TRY"},"contacts":10000,"sms_granted":7043,"email_granted":7972,"events":{"page_view":123730,"cart_add":36356,"purchase":21649}}
> 
> 404 0.004301
> scc-client/src/components/BriefLibrary.vue:81:        :maxlength="60" @keydown.enter="commitName(name)" @keydown.esc="naming = { kind: 'none' }" @blur="commitName(name)" />
> scc-client/src/components/BriefLibrary.vue:92:              :maxlength="60" @click.stop @keydown.enter="commitName(name)" @keydown.esc="naming = { kind: 'none' }" @blur="commitName(name)" />
> scc-client/src/comp … [113 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src/components && sed -n 1,40p AudiencePanel.vue; cat PlanningProgress.vue | head -30

> result: <script setup lang="ts">
> // The audience of a ready brief: who can be reached, the rule in words (each condition with what
> // it filters on), warnings, and how the audience narrows on each channel.
> import { computed } from 'vue'
> import { fmt, type Audience } from '@/api'
> import Funnel from '@/components/Funnel.vue'
> import Venn from '@/components/Venn.vue'
> 
> const props = defineProps<{ audience: Audience }>()
> 
> // The headline is who can actually be reached on the channels the brief asked for.
> const channels = computed(() => (props.audience.channels.length ? props.audience.channels : (['sms', 'em … [3082 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client/src && sed -n 868,890p api-types.ts; grep -n "step:" api-types.ts

> result:             progress: components["schemas"]["AttemptProgress"];
>             /** Format: date-time */
>             since: string;
>             /**
>              * @description discriminator enum property added by openapi-typescript
>              * @enum {string}
>              */
>             status: "planning";
>         };
>         Problem: {
>             /** @enum {string} */
>             field: "sms" | "email_subject" | "email_body";
>             /** @enum {string} */
>             kind: "empty" | "unknown_placeholder" | "not_gsm" | "too_long";
>             message: string;
>         };
>         ProblemDelive … [320 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client && timeout 90 npx vue-tsc --noEmit -p tsconfig.app.json 2>&1 | tail -5; echo rc=$?

> result: (eval):1: command not found: timeout
> rc=0


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client && ls tsconfig*; npx vue-tsc --noEmit -p tsconfig.app.json 2>&1 | tail -5; echo rc=${pipestatus[1]}

> result: tsconfig.app.json  708B
> tsconfig.json  119B
> tsconfig.node.json  558B
> src/components/DeliveryList.vue(34,35): error TS2322: Type 'Promise<InfiniteQueryObserverResult<InfiniteData<{ next: number; rows: { attempts: number; channel: "sms" | "email"; contact_id: number; detail: string; id: number; person: { city: string; email: string; name: string; phone: string; }; provider_id: string; status: "pending" | ... 4 more ... | "cancelled"; updated_at...' is not assignable to type 'Awaitable<void>'.
>   Type 'Promise<InfiniteQueryObserverResult<InfiniteData<{ next: number; rows: { attempts: number; chann … [1073 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client && npx vue-tsc --noEmit -p tsconfig.app.json 2>&1 | grep -o "^src[^(]*([0-9,]*): error TS[0-9]*: .\{0,90\}"; ls; grep -n "auto-import\|AutoImport\|dts" vite.config.ts

> result: Exit code 1
> src/components/BriefView.vue(36,15): error TS2304: Cannot find name 'useToast'.
> src/components/CampaignPanel.vue(190,7): error TS6133: 'sectionNotes' is declared but its value is never read.
> src/components/CampaignPanel.vue(234,15): error TS2304: Cannot find name 'useToast'.
> src/components/DeliveryList.vue(34,35): error TS2322: Type 'Promise<InfiniteQueryObserverResult<InfiniteData<{ next: number; rows: { attempts: n
> src/library.ts(21,17): error TS2304: Cannot find name 'useToast'.
> public/
> src/
> .dockerignore  18B
> .gitignore  253B
> Dockerfile  622B
> auto-imports.d.ts  1.9K
> bun.lock  9 … [232 more characters]


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client && cat tsconfig.app.json package.json | grep -n "include\|scripts\|build\|check\|tsc" ; grep -n useToast auto-imports.d.ts

> result: 2:  "extends": "@vue/tsconfig/tsconfig.dom.json",
> 4:    "tsBuildInfoFile": "./node_modules/.tmp/tsconfig.app.tsbuildinfo",
> 11:    /* Strictness beyond "strict" (from @vue/tsconfig) */
> 12:    "noUncheckedIndexedAccess": true,
> 22:  "include": ["src/**/*.ts", "src/**/*.tsx", "src/**/*.vue"]
> 29:  "scripts": {
> 31:    "build": "vue-tsc -b && vite build",
> 51:    "@vue/tsconfig": "^0.9.1",
> 54:    "vue-tsc": "^3.3.14"
> 1 matches in 1 files:
> 
> auto-imports.d.ts:24:const useToast: typeof import('./node_modules/@nuxt/ui/dist/runtime/composables/...


> tool: Bash — cd ~/Projects/InsiderCase/scc/scc-client && cat Dockerfile | grep -n "RUN\|build"; cat tsconfig.json

> result: 8:FROM oven/bun:1.4-alpine AS build
> 11:RUN bun install --frozen-lockfile
> 13:RUN bun run build
> 17:COPY --from=build /app/dist /usr/share/nginx/html
> {
>   "files": [],
>   "references": [
>     { "path": "./tsconfig.app.json" },
>     { "path": "./tsconfig.node.json" }
>   ]
> }


### Claude · 2026-12-06 15:56

I found 10 bugs, all confirmed by reading the code path and, where the contract matters, the backend handler. One of them likely breaks the production build. I changed nothing.

## Findings

**1. High: the type check fails, so `bun run build` should fail too, including the Docker build.** `scc-client/tsconfig.app.json:22`
- `npx vue-tsc --noEmit -p tsconfig.app.json` (the same config `vue-tsc -b` builds) gives 5 errors:
  - `useToast` is not found in `library.ts:21`, `BriefView.vue:36` and `CampaignPanel.vue:234`. The generated `auto-imports.d.ts` sits at the client root, but `include` only covers `src/**`.
  - `DeliveryList.vue:34`: the `useInfiniteScroll` callback returns a Promise of a result where `void` is expected.
  - `CampaignPanel.vue:190`: `sectionNotes` is never used.
- The build script is `vue-tsc -b && vite build`, and the Dockerfile runs it. I didn't run `-b` itself because it writes a build cache.
- Fix: add `auto-imports.d.ts` and `components.d.ts` to `include`, write the callback as `async () => { await list.fetchNextPage() }`, and remove `sectionNotes`.

**2. Medium: AI options are made from the last saved text, so Apply can wipe what the marketer just typed.** `CampaignPanel.vue:145-178`, backend `campaign/options.go:65`
- Steps: edit the SMS, then within a second click "Shorter" (or do it while the edit is blocked as "not saved until fixed"), pick an SMS option, Apply.
- Result: the option is a shorter version of the old saved SMS, and the new edit is overwritten.
- Fix: in `ask()`, save the pending edit first (or send the current `edit` text), and disable the quick buttons while `changed`.

**3. Medium: leaving the Message page mid-write offers "Write the messages" again and starts a second AI run.** `CampaignPanel.vue:41-58, 390`
- The writing state lives only in the component, and `createCampaign`'s result is never put in the cache.
- Steps: click Write, go to another page while it streams, come back. The first run keeps going on the server, `latest` is still empty, so the button is back. Clicking it costs a second AI call and adds a second version.
- Fix: put the created campaign in the cache, and keep "writing" state per campaign (module level or query cache) so the page can show it on return.

**4. Medium: unsaved edits are dropped silently on navigation.** `CampaignPanel.vue:70-91`
- Edits that fail the local check (an empty field, a half-typed `{{var}}`) never save, and nothing warns on leave: no route-leave guard, no `beforeunload`. Closing the tab within the 1 s debounce also loses the edit.
- The sidebar's Approve step is reachable while "Not saved yet" even though Next is disabled. If a pending save then fails, the error is shown nowhere because the panel is gone.
- Fix: save immediately (or confirm) on route leave and `beforeunload`, and block the Approve step while `changed`.

**5. Medium: a bad or deleted brief link shows blank skeletons for about 30 s before the error.** `queries.ts:73-81`
- `useBrief` has `retry: 5` with backoff of 1+2+4+8+15 s, and it retries a 404 too. `curl /api/b/<zero uuid>` returns 404 in 4 ms.
- Fix: `retry: (n, e) => !(e instanceof ApiError && e.status < 500) && n < 5`.

**6. Medium (accessibility): message text can't be edited from the keyboard.** `SmsPreview.vue:19-20`, `EmailPreview.vue:20, 28-29`
- Editing opens only on `@dblclick` on plain divs, which have no `tabindex`, no role and no Enter handler. The only keyboard route is "Insert variable", which forces a variable insert.
- Fix: add `tabindex="0"`, `role="button"` and `@keydown.enter="$emit('edit')"`.

**7. Low: double-clicking a clarify option skips the next question.** `Questions.vue:29-32`
- Each click queues `setTimeout(() => go(at.value + 1))`, and `at` is read when the timer fires. Two quick clicks on question 1 land on question 3, with question 2 unanswered and Continue disabled.
- Fix: capture the index (`const i = at.value; setTimeout(() => go(i + 1))`) or ignore clicks while a timer is pending.

**8. Low: the deliveries list goes stale when sending finishes.** `SendPanel.vue:23`, `DeliveryList.vue:28`
- Polling stops once the campaign is no longer live, and nothing reloads deliveries on that change. The last ~2 s of rows (about 190 at 95/s) stay "pending" next to a "completed" badge.
- Fix: also invalidate `['deliveries', campaignId]` in the status watcher.

**9. Low: the open brief's sidebar icon stays "draft" after planning finishes.** `queries.ts:73-81`, `BriefLibrary.vue:14`
- The list reloads only when the unread count grows, and that only counts briefs that aren't open. The icon stays wrong until the window regains focus.
- Fix: invalidate `keys.briefs` when the polled status leaves `planning`.

**10. Low: an approve 409 for an unaccepted warning can leave the marketer stuck.** `ReviewPanel.vue:34-42`, `queries.ts:46-48`
- If the audience is recounted between review and approve and a new warning appears, only the campaign is reloaded. The review stays cached under the same version, so the new warning's checkbox never shows.
- Fix: also invalidate `['review', id]` on a 409.

Smaller ones:
- `unread.ts:31` stops watching a brief on any poll error, a network blip included, so its unread dot never appears. Only drop it on a 404.
- The ⋯ buttons in `BriefLibrary.vue:96, 113` are `opacity-0` even when focused by keyboard, and folder headers (`:87`) are clickable divs that can't be focused.
- The delete dialog says "Brief #{internal id}" while everything else in the UI shows the uid (`LibraryDialogs.vue:20`).

## Checked and sound
- **Autosave:** typing during a save is never overwritten, saves go one at a time, a 409 reloads the campaign, and there are no saves after approval (`save()` checks it and the server refuses).
- **Approve:** can't double-submit (the button is disabled while pending, and the server treats a repeat of the same version as done); a stale version gets a 409.
- **Pause/resume/stop:** run one at a time, and Stop asks for confirmation.
- **Planning polling:** stops once planning is no longer in progress.
- **Unread tracking:** only one interval exists for the whole app.
- **Deep links:** `/briefs/<uid>/approve|sending|message` each check their own preconditions, and FlowNav only opens steps up to the current one plus one.
- **AI unavailable:**
  - Generation with no key: the 503 / `failed` stream event shows as a notice.
  - Options call with no key: the error shows as a notice and Suggest can be retried.
  - Over the rate limit: the 429 from the limiter is shown.
- **Page switching:** pages are keyed by page and uid, so edit state can't leak from one brief to another.
- **Folder name input:** Enter, Escape and blur don't double-commit.
- **Narrow windows:** the deliveries grid scrolls inside its own box.
- **Types:** the hand-written planning progress type matches the generated API type.
