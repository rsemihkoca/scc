# 2026-11-29_main-session_subagent-30

Exported from Claude Code and redacted (see ai-sessions/README.md).


## User · 2026-12-03 15:53

Research (web search + read sources) how experienced teams structure small Go HTTP services for maximum readability and fast code review, for a developer coming from Java who does NOT want a DI container. Medium breadth. Look at: Go official "Organizing a Go module" (go.dev/doc/modules/layout), Mat Ryer "How I write HTTP services in Go after 13 years" (Grafana blog, 2024), Ben Johnson "Standard Package Layout", Alex Edwards / Peter Bourgon "Go best practices", golang-standards/project-layout criticism (Russ Cox issue), "package by feature vs layer" in Go, "accept interfaces return structs", consumer-defined small interfaces, constructor injection via plain structs in main (manual wiring), table-driven tests, httptest, where tests live (same dir _test.go vs external test package `package foo_test`; Go cannot put tests in a separate directory and still test unexported code; a separate tests/ dir only works for black-box tests), go workspaces (go.work) for multi-module monorepos, sqlc for type-safe SQL (generate Go from SQL so less handwritten code), and typed enums via `type X string` consts.
Return a concise report (max ~500 words): 8-12 concrete conventions with one-line justification and the source each came from, plus a recommended folder layout for a repo that has: one Go HTTP service ("brief": stores marketing briefs with a status lifecycle and calls an LLM), one pure Go library package ("dsl": a JSON rule language with validator and SQL compiler, no I/O), per-brand seed data containers, and a Vue frontend. Also state clearly the tradeoffs of putting tests in a separate folder vs next to code in Go.


> tool: ToolSearch — {"query": "select:WebSearch,WebFetch"}

> result: 


> tool: WebFetch — Summarize recommended layouts: internal/, cmd/, server project layout, multiple packages, key quotes.


> tool: WebFetch — List the main conventions: NewServer constructor, run function, routes.go, handler funcs returning http.Handler, encode/decode helpers, validator interface, testing approach, dependencies passed as args. Key quotes.


> tool: WebFetch — Summarize the 4 tenets: root package for domain types, group subpackages by dependency, shared mock subpackage, main package ties together. Key quotes.


> tool: WebFetch — What did Russ Cox say about this layout not being a standard? Quote key lines.

> result: Here's a summary of the layouts that the official Go doc, "Organizing a Go module", recommends.
> 
> ## Basic package and basic command
> - **Package:** all the code lives in the root directory. It's a single module with a single package, and the package name matches the last part of the module path (`module github.com/someuser/modname` → `package modname`). You can split it across several files in the same directory, and they all declare `package modname`.
> - **Command:** one or more files in the root, all declaring `package main`. Putting `func main` in `main.go` is "just a convention." Users insta … [3064 more characters]

> result: Here's a summary of the four tenets in Ben Johnson's "Standard Package Layout" (2016).
> 
> **1. The root package holds domain types**
> The top-level package describes the application's domain: simple data structures like a `User` struct and interfaces like `UserService`. It can include types that act on other domain types, such as a poller, but nothing that calls external services or databases.
> - Key quote: "The root package should not depend on any other package in your application!"
> 
> **2. Group subpackages by dependency**
> Each external dependency gets its own subpackage, which acts as an adapter … [2025 more characters]

> result: Russ Cox (@rsc) opened Issue #117 on April 9, 2021. These are his main points:
> 
> - **The README isn't accurate either.** He accepted that the README says the repo isn't official. But he said even its claim to describe common layout patterns in the Go ecosystem "is not accurate."
> - **The `pkg` directory isn't typical.** He wrote that "the vast majority of packages in the Go ecosystem do not put the importable packages in a pkg subdirectory."
> - **It's too complex.** In his words, "what is described here is just very complex, and Go repos tend to be much simpler."
> - **The org name is misleading.** … [447 more characters]

> result: # Mat Ryer's conventions for HTTP services in Go
> 
> **1. `NewServer` constructor**
> - A single constructor takes every dependency as an argument and returns an `http.Handler`.
> - It creates its own mux, registers routes and wraps the result in middleware that applies everywhere, such as CORS, auth and logging.
> - When a test doesn't need a dependency, it passes `nil`.
> - Quote: "NewServer is a big constructor that takes in all dependencies as arguments"
> 
> **2. Dependencies passed as arguments**
> - Handlers are no longer methods on a server struct. Each one receives only the dependencies it needs.
> - He … [3387 more characters]


### Claude · 2026-12-03 15:54

I read four of the sources in full: the go.dev layout guide, Mat Ryer's 2024 Grafana post, Ben Johnson's "Standard Package Layout" and Russ Cox's issue #117. The rest comes from Go documentation I know well but didn't re-fetch this session: the CodeReviewComments wiki, the TableDrivenTests wiki, the `go` command docs, Bourgon's "Go best practices" (2016) and the sqlc docs. I didn't find Alex Edwards' layout article, so nothing below is credited to him.

## Conventions

1. **Put the binary in `cmd/<name>/main.go` and service code in `internal/`.** Code under `internal/` can't be imported by other modules, so you can refactor it freely. (go.dev "Organizing a Go module")
2. **Don't use golang-standards/project-layout, and don't add a `pkg/` folder.** Russ Cox said the repo "is not a Go standard", "the vast majority of packages… do not put importable packages in pkg", and real Go repos "tend to be much simpler". (rsc, issue #117)
3. **Keep `main` to one line that calls `run(ctx, args, getenv, stdout) error`.** Startup becomes testable, and errors return in one place instead of `log.Fatal` calls scattered around. (Ryer 2024)
4. **Wire dependencies by hand in `run`, using constructors with explicit arguments.** `NewServer(logger, store, llm) http.Handler` won't compile if an argument is missing, while a struct lets you skip a field without noticing. This replaces Spring-style DI. (Ryer 2024; Johnson's "main ties dependencies together"; Bourgon "make dependencies explicit")
5. **Keep every route in one `routes.go`.** A reviewer can see the whole API, and which middleware wraps which route, in a single file. (Ryer 2024)
6. **Write handlers as `func handleX(deps) http.Handler` closures, with request and response types declared inside them.** Each handler only gets the dependencies it actually uses. (Ryer 2024)
7. **Accept interfaces, return structs, and define small interfaces where they are used.** `brief` should declare its own `type LLM interface{ Complete(ctx, prompt) (string, error) }` rather than import a large interface from the provider package. The official wording: "interfaces generally belong in the package that uses values of the interface type." (Go CodeReviewComments; Johnson)
8. **Organise by feature or domain, not by layer.** A `brief/` package with model, store and handlers together avoids names like `controllers.BriefController` and import cycles between layers. (Johnson: group by dependency, reject Rails-style layouts)
9. **Model status values as typed string constants**, e.g. `type Status string; const StatusDraft Status = "draft"`, and add a `CanTransition(to Status) bool` method. The compiler catches mixed-up types, the values stay readable in JSON and SQL, and you need no enum library. (common idiom)
10. **Generate database code with sqlc.** You write plain SQL and get typed Go functions, so reviewers read the SQL instead of a lot of hand-written scanning code. (sqlc docs)
11. **Use table-driven tests plus `httptest`.** Each new case is one line in a table, which makes test diffs easy to review. Use `httptest.NewRecorder` for single handlers and `httptest.NewServer` (or Ryer's run-in-a-goroutine pattern) for end-to-end tests. (Go wiki TableDrivenTests; Ryer)
12. **Use `go.work` only for local multi-module development.** The `go` docs advise against committing it. A single `go.mod` at the root is simpler unless `dsl` needs its own version. (cmd/go docs)

## Recommended layout

```
/go.mod                  # one module (split dsl/ into its own module only if it must be versioned separately)
/cmd/brief/main.go       # main → run(); all manual wiring happens here
/internal/brief/         # feature package
    brief.go             # Brief type, Status consts, transition rules (pure)
    service.go           # use cases; declares the small LLM and Store interfaces it needs
    handlers.go  routes.go  server.go (NewServer)
    store_postgres.go    # wraps code generated by sqlc
    *_test.go
/internal/llm/           # concrete LLM client (returns a struct)
/internal/db/            # schema.sql, queries/*.sql, sqlc.yaml, gen/
/dsl/                    # pure library: ast.go validate.go compile_sql.go, testdata/*.json
/seed/<brand>/           # Dockerfile + seed SQL/JSON for each brand
/web/                    # Vue app
/deploy/ docker-compose.yml  Makefile
```

`dsl/` sits at the top level, outside `internal/`, because it is a real library that other code may import.

## Tests in a separate folder vs next to the code

- **Next to the code (`foo_test.go` in the same folder):** this is the only way to test unexported code (`package foo`). It is also what `go test ./...` and every Go developer expect.
- **External test package (`package foo_test`), same folder:** it can only see exported names, so it tests the package the way a caller would. The test still lives next to the code it covers. This is a good default for `dsl`.
- **Separate `tests/` folder:** this works only for black-box tests through the public API or over HTTP. It suits slow integration or end-to-end tests that should be kept apart from unit tests, usually with a `//go:build integration` tag. The costs are that unexported code can't be tested from there, you end up exporting things just so tests can reach them, and tests drift away from the code they cover. The Java habit of putting all tests under `src/test` doesn't fit Go. Keep a `tests/` folder (or `e2e/`) for end-to-end tests against docker-compose only.

Sources: go.dev/doc/modules/layout · grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years · gobeyond.dev/standard-package-layout · github.com/golang-standards/project-layout/issues/117 · go.dev/wiki/CodeReviewComments · go.dev/wiki/TableDrivenTests · peter.bourgon.org/go-best-practices-2016 · docs.sqlc.dev
