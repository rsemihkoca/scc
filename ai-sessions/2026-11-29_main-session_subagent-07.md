# 2026-11-29_main-session_subagent-07

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-06 08:21

Research Restate (restate.dev, durable execution engine) as of December 2026, for a decision. Use web search and the official docs/GitHub (restatedev/restate, restatedev/sdk-go); cite URLs; mark anything you could not verify. Do NOT edit any files.

Context: Go 1.27 service (Huma HTTP, pgx/Postgres) for an Insider One case "Smart Campaign Composer". Today: a brief is planned by 2–N Claude calls (read the brief, then one rule per clarification option, each validated and counted against Postgres), with an in-process per-brief lock, a "planning" placeholder row and a manual retry if the process died. Next to build: campaign (draft → approved → sending ⇄ paused → completed/stopped), human approval freezes recipients (contact, channel) rows, async sending to a mock SMS/email provider that returns errors, delays and 429 with Retry-After; requirements: ≤100 messages/s PER CHANNEL across everything, retries with backoff, the same person never gets the same message twice (idempotency key per delivery), consent re-checked at send time, pause/resume/stop, a live dashboard (sent/failed/pending counts) and a metrics endpoint. Single machine, docker compose; reviewers run `docker compose up`. The owner likes "continue where it left off when a service goes down" and wonders whether Restate also gives monitoring/UI. Current plan without Restate: deliveries table as outbox, workers claim with FOR UPDATE SKIP LOCKED + lease, x/time/rate limiter per channel, cenkalti/backoff.

Answer concretely:
1. What Restate is and how it runs (single binary/container? storage? resource use; license).
2. Go SDK maturity and API (services, virtual objects, workflows, ctx.Run journaling, durable timers/sleep, awakeables, promises, retries policy, cancellation/kill, idempotency keys on invocations). Show small Go code sketches for: (a) brief planning as a virtual object keyed by brief id; (b) a campaign send as a workflow with pause/resume/stop; (c) one delivery with retry honouring Retry-After and exactly-once-ish side effects.
3. Rate limiting: does Restate have built-in rate limiting / concurrency limits per key or per service (2026 state)? How would you enforce 100/s per channel across all campaigns with Restate? 
4. Observability: the Restate UI / CLI (invocation list, journal inspection, retries, kill/pause), metrics (Prometheus?), OpenTelemetry tracing. Can it serve as our "monitoring"? Can our own dashboard query it (SQL introspection API)?
5. "Pipelines": does Restate have any pipeline/stream-processing feature (e.g. Kafka subscriptions, event ingestion)? Clarify what exists.
6. Fit for this project: for planning and for sending separately — what code/complexity it removes vs adds compared with the Postgres outbox design, failure modes, testing (can tests run without the Restate server? test environment/testcontainers?), how reviewers run it in compose, risks (version churn, debugging, learning curve for reviewers at Insider).
7. Recommendation: adopt for sending only / planning only / both / neither, with reasons, and the migration order. Keep the final answer under ~1200 words plus code sketches.


> tool: ToolSearch — {"query": "select:WebSearch,WebFetch"}

> result: 


> tool: WebSearch — {"query": "restatedev restate release 2026", "mode": "standard"}


> tool: WebFetch — Latest release version and date, stability status (beta/GA), features listed, license, Go version requirement, testing support (test environment / testcontainers).


> tool: WebFetch — Latest release version and date, license, how it runs (single binary, storage), docker image name, ports, any mention of UI, rate limiting, concurrency limits, Kafka.

> result: Web search results for query: "restatedev restate release 2026"
> 
> Links: [{"title":"restate.dev","url":"https://restate.dev/blog/tags/Releases"},{"title":"github restatedev/restate v1.6.2","url":"https://newreleases.io/project/github/restatedev/restate/release/v1.6.2"},{"title":"3 22020 2026 05 11 reply","url":"https://www.sec.gov/files/litigation/apdocuments/3-22020-2026-05-11-reply.pdf"},{"title":"SAN FRANCISCO and AUSTIN, TX","url":"https://gong.io/press/gong-unveils-new-ai-innovations-to-help-revenue-teams-drive-growth-at-scale"},{"title":"For more information on all the changes released in … [2583 more characters]

> result: - **Latest release version and date:** Not stated. The Releases section is empty.
> - **License:** A License file is linked, but the page doesn't name the license type.
> - **How it runs:** The page offers "pre-built binaries of the CLI and the server for MacOS and Linux." It doesn't say whether the server is a single binary.
> - **Storage:** Not mentioned.
> - **Docker image:** `docker.restate.dev/restatedev/restate:latest`
> - **Ports:** 8080, 9070, and 9071 are published in the sample `docker run` command. The page doesn't say what each port is for.
> - **UI:** Yes. The page says "Restate includes a UI … [156 more characters]

> result: - **Latest release version and date:** Not stated. The Releases section on the page is empty.
> - **Stability status:** The page does not label the SDK beta or GA. It says "This library follows Semantic Versioning," and its compatibility table is headed "sdk-go 1.0." It also says older "0.x" releases are "legacy and deprecated."
> - **Features:** The SDK is for writing Restate services in Go. The page mentions an ingress SDK for calling handlers from outside a Restate context, and options such as WithAbortTimeout, WithEnableLazyState, and WithInvocationRetryPolicy, some of which require specific R … [367 more characters]


> tool: Bash — Fetch Restate release info from GitHub

> result: v1.8.2-preview.1 2026-12-02T21:39:32Z
> v1.8.1-hotfix.3 2026-11-20T23:19:47Z
> v1.8.1-hotfix.2 2026-11-02T12:56:28Z
> v1.7.14 2026-10-22T15:25:01Z
> v1.8.1 2026-10-21T12:31:17Z
> v1.8.0 2026-10-14T09:29:25Z
> v1.8.0-rc.3 2026-10-13T12:39:30Z
> v1.8.0-rc.2 2026-10-08T18:48:55Z
> ---
> x/tunnel/v0.1.2 2026-11-06T14:26:29Z
> v1.2.0 2026-10-28T16:12:26Z
> v1.1.0 2026-09-22T10:04:26Z
> v1.0.4 2026-08-21T07:53:36Z
> v1.0.3 2026-08-14T15:41:04Z
> v1.0.2 2026-07-14T08:34:52Z
> ---
> NOASSERTION
> .claude .github .gitignore .tools LICENSE MIGRATION.md README.md RELEASING.md awakeables.go buf.yaml codec.go context.go encoding error.go e … [307 more characters]


> tool: Bash — Read Restate 1.8.0 release notes and license

> result: # Restate v1.8.0 🎉
> 
> ## ✨ Release Highlights
> 
> ### 🚦 VQueues On by Default
> 
> Virtual Queues, the new invocation scheduler powering Restate's [flow control features](https://docs.restate.dev/services/flow-control), are now on for every cluster, no opt-in required. Scopes, limit keys and scoped Virtual Object targets work out of the box.
> 
> > ⚠️ **Read before upgrading**: all nodes must run **v1.7.3 or newer** first, and each partition runs a one-time migration during which it is unavailable. See [Upgrade & Rollback Guidance →](https://github.com/restatedev/restate/blob/main/release-notes/v1. … [9298 more characters]


> tool: WebFetch — Explain fully: what flow control features exist (concurrency limits, rate limits per key, scopes, limit keys), how they're configured (per service, per handler, per call option), whether there is a requests-per-second rate limit or only concurrency limits, server version requirements, Go SDK support, and give config/code examples verbatim.

> result: ## Flow control in Restate
> 
> **Today, Restate supports only concurrency limits.** The page does not describe per-key rate limits, requests-per-second limits, or throttling. It lists throttling and rate limits, invocation priorities, and finite queue limits as planned for later releases.
> 
> ### Features available now
> 
> - **Concurrency limits:** The maximum number of invocations that may run concurrently for a scope. The only limit type today is `concurrency`.
> - **Scopes:** A namespace that carries a concurrency budget and also becomes part of the identity of invocations and resources. Idempotency k … [2723 more characters]


> tool: Bash — Clone Go SDK and inspect retry and error APIs

> result: module github.com/restatedev/sdk-go
> 
> [28 more lines]mocks/
> protoc-gen-go-restate/
> tunnel/
> go.mod  3.2K
> go.sum  13.6K
> test_env.go  6.1K
> test_env_test.go  1.7K
> retry_options.go:19:func (w withMaxRetryAttempts) BeforeRun(o *options.RunOptions) {
> retry_options.go:24:func (w withMaxRetryAttempts) BeforeRetryPolicy(p *options.InvocationRetryPolicy) {
> retry_options.go:31:func WithMaxRetryAttempts(maxAttempts uint) withMaxRetryAttempts {
> retry_options.go:42:func (w withInitialRetryInterval) BeforeRun(o *options.RunOptions) {
> retry_options.go:47:func (w withInitialRetryInterval) BeforeRetryPolicy(p *op … [1856 more characters]


> tool: Bash — Inspect retryable error, testing env, context API

> result: }
> 
> // RetryableError finishes an attempt with a non-terminal failure: the invocation (or a
> // Run closure) is retried rather than completed. It carries a [Code] and a message,
> // wraps the underlying error, and implements the error interface. Returning one from a
> // handler or Run closure is equivalent to returning any non-terminal error - Restate
> // retries - except that its code is carried through. Use [RetryableErrorf] or
> // [ToRetryableError] to construct one.
> type RetryableError = errors.RetryableError
> 
> // RetryableErrorOption customizes a [RetryableError]. Pass it to [ToRetryableError].
>  … [8851 more characters]


> tool: Bash — Inspect scope/limit-key, futures, options, examples

> result: 10:func (w withScope) BeforeClient(opts *options.ClientOptions) {
> 14:// WithScope sets the scope within which invocations made through this client are routed.
> 15://
> 16:// It is a client-level option: pass it when constructing a client (e.g. via [Service],
> 17:// [Object] or [Workflow], or the equivalent ingress constructors) and it applies to
> 18:// every Request, RequestFuture and Send made through that client. An empty scope is a
> 19:// no-op, leaving the invocation unscoped.
> 20:func WithScope(scope string) withScope {
> 33:func (w withHeaders) BeforeRequest(opts *options.RequestOptions) {
> 37:fun … [2585 more characters]


> tool: Bash — Check mocks, delay option, ingress client

> result: x:
> total 0
> drwxr-xr-x@  5 rsemihkoca  wheel   160 Dec  6 11:22 .
> drwxr-xr-x@ 45 rsemihkoca  wheel  1440 Dec  6 11:22 ..
> drwxr-xr-x@ 17 rsemihkoca  wheel   544 Dec  6 11:22 mocks
> drwxr-xr-x@ 12 rsemihkoca  wheel   384 Dec  6 11:22 protoc-gen-go-restate
> drwxr-xr-x@ 22 rsemihkoca  wheel   704 Dec  6 11:22 tunnel
> (eval):1: no matches found: --include=*.go
> package main
> 
> import (
> 	"context"
> 	"fmt"
> 	"log/slog"
> 	"os"
> 
> 	restate "github.com/restatedev/sdk-go"
> 	"github.com/restatedev/sdk-go/server"
> )
> 
> type Greeter struct{}
> 
> func (Greeter) Greet(ctx restate.Context, name string) (string, error) {
> 	return  … [2225 more characters]


> tool: Bash — Find delay and limit-key options

> result: ./options.go:41:func WithName(name string) withName {
> ./rpc.go:249:func WithLimitKey(limitKey string) withLimitKey {
> ./rpc.go:269:func WithDelay(delay time.Duration) withDelay {
> .mockery.yaml  364B
> README.md  2.1K
> go.mod  799B
> go.sum  3.2K
> helpers.go  11.5K
> mock_AfterFuture.go  3.0K
> mock_AttachFuture.go  3.2K
> mock_AwakeableFuture.go  4.3K
> mock_Client.go  6.2K
> mock_Context.go  50.2K
> 15 matches in 2 files:
> 
> ingress/requester.go:45:func Service[I any, O any](c *Client, serviceName, handlerName string, opts ....
> ingress/requester.go:66:func Object[I any, O any](c *Client, serviceName, objectKey, h … [549 more characters]


> tool: WebFetch — How does SQL introspection work: endpoint (admin API path /query?), tables available (sys_invocation, sys_journal, state etc.), example queries, can external apps query it over HTTP, response format.

> result: The server returned HTTP 404 Not Found.
> 
> The response body was not retrieved. If this URL requires authentication, use an authenticated tool (e.g. `gh` for GitHub, or an MCP-provided fetch tool) instead of WebFetch.


> tool: WebFetch — How to enable OpenTelemetry tracing in Restate server; config keys; which exporters (OTLP); what spans exist. Also any mention of Prometheus metrics endpoint.


> tool: WebFetch — What invocation management operations exist: cancel, kill, pause, resume, restart, purge; via UI/CLI/admin API. Summarize with commands.

> result: The server returned HTTP 404 Not Found.
> 
> The response body was not retrieved. If this URL requires authentication, use an authenticated tool (e.g. `gh` for GitHub, or an MCP-provided fetch tool) instead of WebFetch.

> result: The page covers only two invocation management operations, **cancel** and **kill**. It doesn't mention pause, resume, restart, or purge.
> 
> - **Cancel:** The page gives a command. Replace the ID with your invocation ID:
>   ```shell
>   curl -X PATCH http://localhost:9070/invocations/<invocation-id>/cancel
>   ```
> - **Kill:** The page names this operation ("kill the invocation") and links to the managing-invocations docs, but it gives no command.
> - **UI:** The page describes the UI only for invoking handlers through the playground, not for managing invocations.
> - **CLI and admin API:** The page doesn' … [271 more characters]


> tool: WebFetch — List all URLs related to: monitoring, metrics, prometheus, tracing/otel, introspection/SQL, UI, managing invocations (pause/resume/kill/restart), kafka, Go SDK (testing, error handling, retries, durable steps, workflows, timers, awakeables, idempotency), resource requirements/deployment docker, flow control.

> result: Here are the matching URLs from the page. The content has no dedicated UI or Go idempotency page, so I've noted those gaps.
> 
> **Monitoring, metrics, and Prometheus**
> - Server logging: https://docs.restate.dev/server/monitoring/logging.md
> - Server tracing (OTEL export of invocations): https://docs.restate.dev/server/monitoring/tracing.md
> - Server Prometheus metrics: https://docs.restate.dev/server/monitoring/metrics.md
> 
> **Tracing (OpenTelemetry)**
> - TypeScript SDK: https://docs.restate.dev/develop/ts/tracing.md
> - Java/Kotlin SDK: https://docs.restate.dev/develop/java/tracing.md
> 
> **Introspection  … [3806 more characters]


> tool: WebFetch — How to query: HTTP endpoint and request format, response formats, tables list, example queries; anything about the UI and what it shows (invocation list, journal, state, timeline).


> tool: WebFetch — Prometheus metrics endpoint path/port, key metric names, any Grafana dashboard.


> tool: WebFetch — Summarize cancel vs kill vs pause vs resume vs restart-as-new vs purge; CLI commands; UI support; semantics of cancel (compensation, propagates to children).


> tool: WebFetch — How to test Go Restate services: testcontainers-based TestEnvironment, mocks package, need for Docker; code examples verbatim.


> tool: WebFetch — Default memory usage / rocksdb memory settings, minimum recommended resources, how to limit memory for a small single node.

> result: **Metrics endpoint:** Restate servers expose Prometheus-format metrics on the NodeCtl port, `5122`, at the `/metrics` path (for example, `localhost:5122/metrics`). Prometheus should scrape that address, such as `[ip]:5122` in the docs' example, at a 30-second interval.
> 
> **Key metrics:**
> - `restate_ingress_requests_total` (counter): ingress requests by state, such as admitted, completed, or throttled.
> - `restate_ingress_request_duration_seconds` (summary): ingress request processing latency.
> - `restate_rocksdb_estimate_live_data_size_bytes` (gauge): live data size in RocksDB databases. So … [457 more characters]

> result: ## Querying over HTTP
> 
> Send SQL to the Restate server's `/query` endpoint on port 9070 as a JSON body with a `query` field:
> 
> ```shell
> curl localhost:9070/query --json '{ "query" : "select * from sys_invocation" }'
> ```
> 
> ## Response formats
> 
> The page doesn't document the HTTP response body. It shows the CLI options instead:
> 
> - `restate sql --json "<query>"` returns JSON.
> - `restate state get <SERVICE_NAME> <SERVICE_KEY>` prints a table by default. `--plain` returns a JSON object, and `--binary` returns base64 for non-UTF-8 values.
> - `restate invocations journal <ID>` supports `--all`, a range su … [1644 more characters]

> result: The page covers testing with the `restatetest` package, but it doesn't mention a mocks package, so I can't say anything about that.
> 
> **Setup:** Install the testing module separately:
> 
> ```bash
> go get github.com/restatedev/sdk-go/testing@latest
> ```
> 
> **Docker:** The utilities use Testcontainers to start a Restate Server in a container, so you need Docker running for the tests to work.
> 
> **Writing a test:** Given this service:
> 
> ```go
> type Greeter struct{}
> 
> func (Greeter) Greet(ctx restate.Context, req string) (string, error) {
>   return fmt.Sprintf("Hello %s!", req), nil
> }
> ```
> 
> Start the environment … [989 more characters]

> result: | Action | Purpose | CLI | curl (PATCH) | UI |
> |---|---|---|---|---|
> | **Cancel** | Stops an invocation and lets handler code roll back and clean up | `restate invocations cancel <id>` | `/invocations/<id>/cancel` | Yes |
> | **Kill** | Immediately stops all calls in the invocation tree, with no compensation. Last resort when cancel fails, such as when endpoints are permanently unavailable | `restate invocations kill <id>` | `/invocations/<id>/kill` | Yes |
> | **Pause** | Manually pauses an invocation, for example to resume it on a different endpoint | `restate invocations pause <id>` | `/invocat … [1875 more characters]

> result: **Default memory usage**
> 
> Restate draws from four main pools, which add up to roughly 4.75 GiB before runtime and network overhead:
> 
> | Pool | Default | Setting |
> |---|---|---|
> | RocksDB | 2 GiB | `rocksdb-total-memory-size` |
> | Query engine | 1 GiB | `admin.query-engine.memory-size` |
> | Bifrost record cache | 250 MiB | `bifrost.record-cache-memory-size` |
> | Invoker | 1.5 GiB | `worker.invoker.memory-limit` |
> 
> The invoker value is a cap on in-flight data, not a fixed allocation.
> 
> **RocksDB settings**
> 
> - `rocksdb-total-memory-size` sets the total budget for RocksDB. Restate splits it between the … [951 more characters]


> tool: WebFetch — Config keys to enable OTLP tracing export (tracing-endpoint?), what it exports, Jaeger example, does Go SDK propagate trace context.


> tool: WebFetch — What Kafka support exists: subscriptions from topics to handlers, ordering per key for virtual objects, config, does Restate produce to Kafka? Any other event ingestion or stream processing / pipeline features?


> tool: WebFetch — Verbatim Go examples for: TerminalError, retry policy on ctx.Run (WithMaxRetryAttempts etc.), service-level invocation retry policy, what happens on max attempts (pause vs kill), default retry policy.

> result: **Enabling OTLP export:** Set the `tracing-endpoint` configuration entry to your trace collector's URL. You can also pass it as the `--tracing-endpoint` flag or the `RESTATE_TRACING_ENDPOINT` environment variable. The URL scheme selects the protocol:
> - `http://` or `https://`: OTLP/gRPC (the default).
> - `otlp+http://` or `otlp+https://`: OTLP/HTTP, usually with a `/v1/traces` path.
> 
> Optionally, `tracing-headers` adds headers to the trace export requests, such as an `authorization` header.
> 
> **What it exports:** Runtime spans for each invocation, exported as soon as each span ends, so running in … [1270 more characters]

> result: The page includes Go examples for terminal and retryable errors, but not for the other topics you asked about.
> 
> **TerminalError** (converting an error and attaching a code):
> ```go
> return restate.ToTerminalError(fmt.Errorf("Something went wrong."), restate.WithErrorCode(500))
> ```
> 
> **Checking for a terminal error:**
> ```go
> if terminalErr := restate.AsTerminalError(err); terminalErr != nil {
>   return terminalErr.Code()
> }
> ```
> 
> **RetryableError** (attaching a status code to a failure that should still be retried):
> ```go
> return restate.ToRetryableError(
>   fmt.Errorf("rate limited by upstream"),
>   res … [653 more characters]

> result: **Kafka support on this page (note: this is the older Kafka support, which the page says will be removed):**
> 
> - **Subscriptions:** A subscription maps a Kafka topic to a handler. Restate consumes the topic and invokes the handler once per event, with each event becoming its own invocation.
> - **Ordering:** For Virtual Object and Workflow handlers, the record key selects the object or workflow instance, and events arrive in partition order. Shared handlers and Service handlers run in parallel with no ordering guarantee.
> - **Keys and payloads:** Record keys must be valid UTF-8. Payloads are JSON- … [1012 more characters]


> tool: WebFetch — What is the standalone Kafka ingress integration: separate binary/container? how it works, status (preview/GA). Any mention of pipelines or stream processing.

> result: **Standalone container:** Yes. The integration is a separate container image (`ghcr.io/restatedev/ingress-integration-kafka`), not part of the Restate server. In the page's words, "The integration runs as its own container and scales independently of the Restate server."
> 
> **How it works:**
> - It consumes the configured Kafka topics using a consumer group.
> - A record mapper converts each record into an invocation. Static mapping sends all records to one service and handler. JSON dynamic mapping picks the target from each record's value using JSON Pointers.
> - It pushes each invocation to your Res … [952 more characters]


> tool: Bash — Confirm workflow, run, sleep signatures

> result: 11 matches in 1 files:
> 
> reflect.go:22:typeOfWorkflowContext       = reflect.TypeOf((*WorkflowContext)(nil)).Elem()
> reflect.go:23:typeOfSharedWorkflowContext = reflect.TypeOf((*WorkflowSharedContext)(nil)).E...
> reflect.go:34:return fmt.Sprintf("%s or %s", typeOfWorkflowContext, typeOfSharedWorkflowCon...
> reflect.go:51:// Where ctx is [WorkflowContext], [WorkflowSharedContext], [ObjectContext], ...
> reflect.go:53:// This function will panic if a mixture of object service and workflow metho...
> reflect.go:118:case typeOfWorkflowContext:
> reflect.go:122:panic(fmt.Sprintf("error when adding handler '% … [3698 more characters]


> tool: Bash — Get Go SDK v1.0.0 date and repo stars

> result: v1.0.0 2026-06-30T15:17:22Z
> testing/v1.0.0 2026-06-30T15:15:07Z
> x/protoc-gen-go-restate/v0.26.0 2026-06-30T15:14:30Z
> x/mocks/v0.26.0 2026-06-30T15:14:47Z
> v0.24.0 2026-04-02T09:00:51Z
> v0.23.0 2026-01-05T11:33:35Z
> v0.22.1 2025-12-16T08:48:29Z
> v0.22.0 2025-11-20T16:52:06Z
> v0.21.1 2025-10-29T15:16:23Z
> v0.21.0 2025-10-20T13:19:30Z
> 70
> 4788


### Claude · 2026-12-06 08:24

I recommend you do not adopt Restate for this case submission. If you adopt it anywhere, use it for brief planning only, after sending is built on the Postgres outbox. It is a poor fit for sending, and its UI and metrics can't replace your dashboard.

## 1. What Restate is
- **How it runs:** one server binary or container, `docker.restate.dev/restatedev/restate:1.8.x`. Ports are 8080 (ingress), 9070 (admin API and the built-in UI) and 5122 (Prometheus `/metrics`). It stores everything on local disk (RocksDB plus its own internal log), so it needs no Postgres or Kafka. Your Go app is a separate HTTP endpoint (for example :9080) that you register with the server.
- **Latest versions:** server v1.8.0 (2026-10-14), v1.8.1 (2026-10-21), and a v1.8.2 preview on 2026-12-02 (from the GitHub releases API).
- **Memory:** the defaults budget about 4.75 GiB (RocksDB 2 GiB, query engine 1 GiB, invoker 1.5 GiB, record cache 250 MiB). The docs give a dev setup of about 1.5 GiB. Set it in compose for reviewers' laptops. https://docs.restate.dev/server/memory.md
- **License:** the server is Business Source License 1.1. You may not offer it as a public hosted Restate platform; running your own services on it is allowed. Not OSI open source. The Go SDK is MIT. https://github.com/restatedev/restate (LICENSE)

## 2. Go SDK
- **Maturity:** v1.0.0 shipped 2026-06-30; latest is v1.2.0 (2026-10-28). It needs Go ≥1.24, so Go 1.27 is fine. 0.x is deprecated. The repo is small (about 70 stars, versus about 4.8k for the server). https://github.com/restatedev/sdk-go
- **What exists (I read the source):**
  - Handler types: Services, Virtual Objects (one handler at a time per key, plus key-value state) and Workflows (`Run` executes once per ID; shared handlers alongside it).
  - `restate.Run` / `RunAsync`: a journaled side effect, with per-step retry options (`WithMaxRetryAttempts`, `WithInitialRetryInterval`, `WithMaxRetryDuration`).
  - Service-level retry policy that can pause or kill on max attempts (`PauseOnMaxAttempts` / `KillOnMaxAttempts`). The default is to retry forever with exponential backoff.
  - Durable timers (`Sleep`, `After`) and waiting on several things at once (`WaitFirst`).
  - External events: awakeables, signals, and workflow durable promises.
  - Calls: `WithIdempotencyKey`, `WithDelay`, `WithScope`, `WithLimitKey`, `CancelInvocation`.
  - Errors: `TerminalError` (stop) vs `RetryableError` (retry).
- **No Retry-After hook (unverified gap):** I found nothing in the Go SDK source that lets an error set the next retry delay. You honour Retry-After yourself by returning it as a value and calling `restate.Sleep`.
- **Cancel / kill / pause / resume:** cancel raises a `TerminalError` at the next await point. Kill stops at once with no cleanup. Pause, resume and restart-as-new also exist, via UI, CLI or `PATCH :9070/invocations/{id}/…`. https://docs.restate.dev/services/invocation/managing-invocations.md

**(a) Brief planning as a Virtual Object keyed by brief ID**
```go
type BriefPlanner struct{ db *pgxpool.Pool; llm *Claude }

// Exclusive per key: replaces the in-process lock.
func (p BriefPlanner) Plan(ctx restate.ObjectContext, _ restate.Void) (PlanResult, error) {
    briefID := restate.Key(ctx)
    read, err := restate.Run(ctx, func(rc restate.RunContext) (BriefReading, error) {
        return p.llm.ReadBrief(rc, briefID) // journaled: not repeated after a crash
    }, restate.WithMaxRetryAttempts(3))
    if err != nil { return PlanResult{}, err }
    for i, opt := range read.Options {
        if _, err := restate.Run(ctx, func(rc restate.RunContext) (Rule, error) {
            r, err := p.llm.RuleFor(rc, opt)
            if err != nil { return Rule{}, err }
            if verr := r.Validate(); verr != nil { return Rule{}, restate.ToTerminalError(verr) }
            return r, p.saveRuleWithCount(rc, briefID, i, r) // UPSERT on (brief_id, idx)
        }, restate.WithName(fmt.Sprintf("rule-%d", i))); err != nil {
            return PlanResult{}, err
        }
    }
    _, err = restate.Run(ctx, func(rc restate.RunContext) (restate.Void, error) {
        return restate.Void{}, p.markPlanned(rc, briefID)
    })
    return PlanResult{BriefID: briefID}, err
}
// HTTP handler: ingress.Object[restate.Void, PlanResult](c, "BriefPlanner", id, "Plan").
//   Send(ctx, restate.Void{}, restate.WithIdempotencyKey("plan-"+id))
```

**(b) Campaign send as a workflow with pause/resume/stop.** Campaign status stays in Postgres as the single source of truth.
```go
type CampaignSend struct{ db *pgxpool.Pool }

func (c CampaignSend) Run(ctx restate.WorkflowContext, _ restate.Void) (Summary, error) {
    id := restate.Key(ctx)
    for {
        st, err := restate.Run(ctx, func(rc restate.RunContext) (string, error) { return c.status(rc, id) })
        if err != nil { return Summary{}, err }
        switch st {
        case "stopped":
            return Summary{Stopped: true}, nil
        case "paused": // durable wait; Resume resolves the promise
            gen, _ := restate.Run(ctx, func(rc restate.RunContext) (int, error) { return c.pauseGen(rc, id) })
            if _, err := restate.Promise[restate.Void](ctx, fmt.Sprintf("resume-%d", gen)).Result(); err != nil {
                return Summary{}, err // a cancel lands here
            }
            continue
        }
        batch, err := restate.Run(ctx, func(rc restate.RunContext) ([]string, error) { return c.nextPending(rc, id, 500) })
        if err != nil { return Summary{}, err }
        if len(batch) == 0 { break }
        for _, dID := range batch {
            restate.ServiceSend(ctx, "Delivery", "Send").Send(dID, restate.WithIdempotencyKey(dID))
        }
        restate.Sleep(ctx, 5*time.Second) // let the batch drain before re-checking status
    }
    _, err := restate.Run(ctx, func(rc restate.RunContext) (restate.Void, error) { return restate.Void{}, c.complete(rc, id) })
    return Summary{}, err
}

func (c CampaignSend) Resume(ctx restate.WorkflowSharedContext, gen int) error {
    return restate.Promise[restate.Void](ctx, fmt.Sprintf("resume-%d", gen)).Resolve(restate.Void{})
}
// Stop: set status='stopped' in the DB (then optionally cancel the invocation).
```
Promises resolve only once, so repeated pause/resume needs a new promise name each time (`resume-<gen>`). One-way calls already sent keep running after a cancel, so every delivery must re-check campaign status itself.

**(c) One delivery, honouring Retry-After**
```go
func (d Delivery) Send(ctx restate.Context, id string) error {
    for attempt := 0; attempt < 8; attempt++ {
        res, err := restate.Run(ctx, func(rc restate.RunContext) (Outcome, error) {
            row, err := d.load(rc, id) // already sent? campaign paused or stopped? consent still given?
            if err != nil { return Outcome{}, err }
            if row.Sent || row.CampaignStopped || !row.Consent { return Outcome{Skip: true}, nil }
            if row.CampaignPaused { return Outcome{RetryAfter: 5 * time.Second}, nil }
            d.limiter[row.Channel].Wait(rc) // in-process x/time/rate, 100/s per channel
            r, err := d.provider.Send(rc, row.Msg, provider.IdempotencyKey(id))
            switch {
            case r.Status == 429: return Outcome{RetryAfter: r.RetryAfter}, nil
            case err != nil && r.Status >= 500: return Outcome{RetryAfter: backoff(attempt)}, nil
            case err != nil: return Outcome{Failed: err.Error()}, d.markFailed(rc, id, err)
            }
            return Outcome{}, d.markSent(rc, id) // UPDATE ... WHERE status<>'sent'
        })
        if err != nil { return err }
        if res.RetryAfter == 0 { return nil }
        if err := restate.Sleep(ctx, res.RetryAfter); err != nil { return err }
    }
    return d.markFailedFinal(ctx, id)
}
```
**Restate does not give exactly-once side effects.** If the process dies after the provider call but before the journal entry is stored, the `Run` body runs again. You still need the per-delivery idempotency key sent to the provider and a guarded `UPDATE` in Postgres, exactly as in the outbox design.

## 3. Rate limiting
- **What exists:** v1.8 turned on "flow control" by default, but it is **concurrency limits only**. They are set by CLI rules (`restate rules set "sms" --concurrency 20`) and selected per call via a scope and limit key. Requests-per-second limits and throttling are listed as planned for later. https://docs.restate.dev/services/flow-control.md
- **How to get 100/s per channel:** call the provider through a scope per channel ("sms", "email") with a concurrency cap as a safety net. The actual 100/s comes from your own `x/time/rate` limiter. That is correct here because there is one app replica on one machine.
- **Alternative:** a Virtual Object per channel that hands out send slots (it returns `t = max(now, next)`, the caller sleeps until `t`). It works, but adds one more serialized invocation per message; I did not measure its throughput.

## 4. Observability
- **UI** (on port 9070): invocation list, journal view, state editing, and cancel/kill/resume/restart.
- **CLI:** `restate invocations list/journal/cancel/kill/pause/resume`; v1.8 added `--json` output for scripts.
- **Prometheus:** `:5122/metrics`, plus Grafana dashboards 24747 and 24748. https://docs.restate.dev/server/monitoring/metrics.md
- **OpenTelemetry:** set `RESTATE_TRACING_ENDPOINT` (OTLP). It exports one span per invocation and per attempt, with `ctx.run` steps as events. Go SDK handler-side tracing is not documented (there is an `examples/otel` folder; unverified). https://docs.restate.dev/server/monitoring/tracing.md
- **SQL introspection:** `POST :9070/query {"query":"select … from sys_invocation"}`. Tables include `sys_journal`, `sys_journal_events`, `sys_inbox`, `sys_promise`, `sys_vqueues` and `state`. https://docs.restate.dev/services/introspection.md
- **Can it be our "monitoring"?** For operations and debugging, yes, and it is good. For the business dashboard (sent/failed/pending per campaign), no. Those counts belong in Postgres. Querying Restate's SQL from your own dashboard is possible but couples you to internal tables (`sys_keyed_service_status` was already renamed in 1.8).

## 5. Pipelines
There is no pipeline or stream-processing engine. What exists is Kafka ingestion: each record becomes a handler invocation, deduplicated by offset and ordered per key for objects. In 2026 this is a separate container, `ghcr.io/restatedev/ingress-integration-kafka` (needs server ≥1.8.1); the old in-server Kafka support is planned for removal. Nothing produces to Kafka, and there are no joins or windows. https://docs.restate.dev/services/integrations/kafka.md

## 6. Fit for this project

**Planning: good fit.**
- **Removes:** the per-brief lock (a Virtual Object runs one handler at a time per key), the "planning" placeholder row and manual retry (the invocation resumes after a crash), and paying again for Claude calls that already finished (they are journaled).
- **Adds:** the server container, deployment registration, and determinism rules. Code outside `Run` must replay identically, and changing code while invocations are in flight risks non-determinism errors.
- **Net:** about 100 lines removed, one container and one concept added.

**Sending: weak fit.**
- **Removes:** lease, reclaim and scheduled-retry code. Durable sleep covers Retry-After.
- **Still needed:**
  - the deliveries table (frozen recipients, dashboard counts, dedupe),
  - the consent check,
  - the provider idempotency key,
  - the rate limiter (Restate has no rate limits).
- **Adds:** two sources of truth (Restate's queued invocations vs `deliveries.status`), awkward pause semantics (one-way calls already queued keep running, so every delivery re-checks status), and journal storage for every recipient.
- **Net:** the outbox with `FOR UPDATE SKIP LOCKED` is simpler and easier to reason about.

**Failure modes:**
- If Restate is down, nothing progresses. Ingress calls fail, so the API needs its own handling.
- If the Restate volume is lost, in-flight work is lost. Postgres stays the truth only if you design it that way.
- In return, a crash of the app itself resumes cleanly.

**Testing:**
- `github.com/restatedev/sdk-go/testing` (v1.0.0) runs a real server through **testcontainers**, so Docker is required.
- `x/mocks` (v0.26, pre-1.0) provides mock contexts for unit tests without the server.
- Business logic inside `Run` closures stays plain Go and is testable without Restate.

**Compose:**
- Add a `restate` service with a volume and a memory limit.
- Add a one-shot registration step: `restate deployments register http://app:9080 --yes` from the `restate-cli` image, or the app POSTs to `:9070/deployments` at startup.
- Healthchecks and ordering are needed so `docker compose up` works first time.

**Risks:**
- Version churn: 1.8 had breaking changes (protocol v3 dropped, concurrency limit semantics changed, a system table renamed), and the Go SDK only reached 1.0 in June 2026.
- The BSL license.
- Learning curve: reviewers at Insider must understand journaling and replay to judge correctness, whereas they read Postgres + `SKIP LOCKED` instantly.
- A per-key journal mismatch is harder to debug than a SQL row.

## 7. Recommendation
**Neither for the core submission. Planning only, as an optional second step if time remains. Never for sending.**

1. Build sending on the Postgres outbox as planned: deliveries table, `SKIP LOCKED` plus lease, per-channel `x/time/rate`, backoff, guarded status updates, provider idempotency key. Dashboard and `/metrics` come from Postgres plus your own Prometheus counters. "Continue where it left off" already holds: expired leases are reclaimed.
2. For planning, first get the same resume behaviour cheaply: a startup sweeper that picks up `planning` rows older than N minutes and re-runs them, skipping rules already saved via `UPSERT` on (brief_id, idx). About 30 lines, no new container.
3. Only if time remains and you want to show durable execution: put planning behind its existing interface, add the Restate container with registration, move planning into the Virtual Object from sketch (a), and keep Postgres as the read model. Mention the Restate UI in the README as an ops tool, not as the dashboard.

This fits the fast, "done over perfect" approach: Restate's strengths (crash resume, journaled LLM calls) matter most for planning. Its gaps (no rate limiting, not exactly-once, a second source of truth) hit exactly the sending requirements.

**Not verified:**
- the exact Go SDK OpenTelemetry integration,
- the UI's exact views (I relied on the README and docs),
- how many calls per second a single Virtual Object key can handle,
- whether newer releases add rate limits beyond "planned".

Sources:
- [restatedev/restate](https://github.com/restatedev/restate)
- [v1.8.0 release notes](https://github.com/restatedev/restate/releases/tag/v1.8.0)
- [restatedev/sdk-go](https://github.com/restatedev/sdk-go)
- [Flow control](https://docs.restate.dev/services/flow-control.md)
- [Managing invocations](https://docs.restate.dev/services/invocation/managing-invocations.md)
- [Introspection](https://docs.restate.dev/services/introspection.md)
- [Metrics](https://docs.restate.dev/server/monitoring/metrics.md)
- [Tracing](https://docs.restate.dev/server/monitoring/tracing.md)
- [Memory](https://docs.restate.dev/server/memory.md)
- [Go testing](https://docs.restate.dev/develop/go/testing.md)
- [Go error handling](https://docs.restate.dev/develop/go/error-handling.md)
- [Kafka invocation](https://docs.restate.dev/services/invocation/kafka.md)
- [Kafka integration](https://docs.restate.dev/services/integrations/kafka.md)
- [Restate blog: releases](https://restate.dev/blog/tags/Releases)
