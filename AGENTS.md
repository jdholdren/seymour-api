# AGENTS.md

This file provides guidance to coding agents when working with code in this repository.

## Path-specific instructions

Follow the nested `AGENTS.md` files for the packages listed below.
When editing API handlers or response-building helpers, follow
`internal/api/AGENTS.md`, including its response shape checks.

## Code paragraphing

- Break function bodies into logical paragraphs separated by blank lines so
  readers can see how the problem is decomposed: ownership lookup, validation,
  encoding, persistence, and result handling, for example.
- Introduce each nontrivial paragraph with a short comment explaining its
  purpose or invariant. Describe why the steps belong together, not merely
  what the next statement does. Avoid generic labels such as "Validate" or
  "Assert", and don't comment every individual statement.
- Keep each operation and its immediate error handling in the same paragraph.
  Start a new paragraph when the responsibility changes; don't bury several
  distinct steps in one uninterrupted block.
- Group struct fields and multiline literals by responsibility when that makes
  identity, configuration, and timestamps easier to distinguish. Keep trivial
  helpers compact rather than adding artificial sections.
- In tests, separate scenario setup, the behavior under test, and expectations
  into commented paragraphs. Use subtests only for genuine table-driven cases,
  not as headings for independent behaviors.
- Do not add tests that only verify trivial behavior already evident from the
  implementation, such as a no-op handler returning success without processing
  input.
- Apply this guidance to production code as well as tests. For readability-only
  changes, preserve control flow, calls, signatures, and serialized identifiers.

## What is Seymour?

Seymour is an RSS feed aggregator moving from single-tenant to multi-tenant. Users subscribe to RSS feeds. The frontend is a separate project (expected at localhost:3000).

## Common Commands

- `make test` — Run all tests (`go test ./...`)
- `go test -run TestName ./internal/path/...` — Run a single test
- `make up-d` — Start all services via docker compose, detached (use this one from an agent session — `make up`/`docker compose up` blocks in the foreground and will hang the session)
- `make build` — Build all Docker images
- `make rb-api` — Rebuild and restart only the API service

## Directory

The API binary lives in `cmd/api`:

- **`cmd/api`** — REST API server (port 4444). HTTP handlers in `internal/api/`. Uses Gorilla Mux for routing.

Packages:

- **`internal/seymour`** — Domain models and the `Service` interfaces that the rest of the app codes against. See `internal/seymour/AGENTS.md`.
- **`internal/mysql`** — MySQL implementation of the `Service` interfaces. See `internal/mysql/AGENTS.md`.
- **`internal/sync`** — RSS feed parsing and sync logic. Parses XML, sanitizes HTML, extracts feed metadata.
- **`internal/api`** — HTTP handlers, auth middleware, OAuth. See `internal/api/AGENTS.md`.
- **`internal/migrations`** — Embedded SQL migration files, run via `golang-migrate`. Read `internal/mysql/AGENTS.md` for shared database conventions.
- **`internal/logger`** — Shared logging setup.
- **`apis/v1`** — Request/response types shared between `internal/api` and API clients. Read `internal/api/AGENTS.md` for shared API conventions.

## Core Dev Loop

The dev loop consists of two main loops, one for making quick edits and changes, the other for testing changes end-to-end.
You should follow these loops during normal iteration of making a change, unless specified by the user to be more iterative:
1. Building Loop
2. After-Building Loop

### Building Loop

1. Make edits
2. Use gopls to detect breakages in the build
3. Write tests (work with user if needing input on what are good tests to have)
4. Run tests with `go test` targeting the affected packages (or ./... if the package is common enough)
5. Repeat until satisfied, then go to after-building loop

### After-Building Loop

1. Make sure the server is started via docker compose -d
2. If not, ask the user to start docker desktop
3. After making changes, use docker compose to rebuild and restart the API container.
4. Changes are now live
5. Repeat until behavior is verified

#### When it's safe to skip

Skip the After-Building Loop only when the diff is provably a no-op on
compiled behavior — e.g. renaming a local variable or unexported
identifier with no other references, reordering declarations, or
comment/doc/formatting changes — and `gopls`/`go build`/`go vet` confirm
there's no reference to it outside the file. "No other reference"
verified by tooling is necessary but not sufficient on its own; still run
the loop at least once for the first behavior-changing edit in a batch,
even if later edits in that batch look safe.

Always run it for:
- Any change to control flow, error handling, or a DB/RPC/HTTP call
- Function signature changes, even when every caller is updated to match.
- Anything affecting wire format: JSON tags, `db` tags, or other serialized identifiers.
- New or bumped dependencies
- Config/env/startup wiring changes

When unsure whether an edit qualifies as a no-op, don't guess — run the
loop.

# The gopls MCP server

These instructions describe how to efficiently work in the Go programming language using the gopls MCP server. You can load this file directly into a session where the gopls MCP server is connected.

## Detecting a Go workspace

At the start of every session, you MUST use the `go_workspace` tool to learn about the Go workspace. ONLY if you are in a Go workspace, you MUST run `go_vulncheck` immediately afterwards to identify any existing security risks. The rest of these instructions apply whenever that tool indicates that the user is in a Go workspace.

## Go programming workflows

These guidelines MUST be followed whenever working in a Go workspace. There are two workflows described below: the 'Read Workflow' must be followed when the user asks a question about a Go workspace. The 'Edit Workflow' must be followed when the user edits a Go workspace.

You may re-do parts of each workflow as necessary to recover from errors. However, you must not skip any steps.

### Read workflow

The goal of the read workflow is to understand the codebase.

1. **Understand the workspace layout**: Start by using `go_workspace` to understand the overall structure of the workspace, such as whether it's a module, a workspace, or a GOPATH project.

2. **Find relevant symbols**: If you're looking for a specific type, function, or variable, use `go_search`. This is a fuzzy search that will help you locate symbols even if you don't know the exact name or location.
   EXAMPLE: search for the 'Server' type: `go_search({"query":"server"})`

3. **Understand a file and its intra-package dependencies**: When you have a file path and want to understand its contents and how it connects to other files *in the same package*, use `go_file_context`. This tool will show you a summary of the declarations from other files in the same package that are used by the current file. `go_file_context` MUST be used immediately after reading any Go file for the first time, and MAY be re-used if dependencies have changed.
   EXAMPLE: to understand `server.go`'s dependencies on other files in its package: `go_file_context({"file":"/path/to/server.go"})`

4. **Understand a package's public API**: When you need to understand what a package provides to external code (i.e., its public API), use `go_package_api`. This is especially useful for understanding third-party dependencies or other packages in the same monorepo.
   EXAMPLE: to see the API of the `storage` package: `go_package_api({"packagePaths":["example.com/internal/storage"]})`

### Editing workflow

The editing workflow is iterative. You should cycle through these steps until the task is complete.

1. **Read first**: Before making any edits, follow the Read Workflow to understand the user's request and the relevant code.

2. **Find references**: Before modifying the definition of any symbol, use the `go_symbol_references` tool to find all references to that identifier. This is critical for understanding the impact of your change. Read the files containing references to evaluate if any further edits are required.
   EXAMPLE: `go_symbol_references({"file":"/path/to/server.go","symbol":"Server.Run"})`

3. **Make edits**: Make the required edits, including edits to references you identified in the previous step. Don't proceed to the next step until all planned edits are complete.

4. **Check for errors**: After every code modification, you MUST call the `go_diagnostics` tool. Pass the paths of the files you have edited. This tool will report any build or analysis errors.
   EXAMPLE: `go_diagnostics({"files":["/path/to/server.go"]})`

5. **Fix errors**: If `go_diagnostics` reports any errors, fix them. The tool may provide suggested quick fixes in the form of diffs. You should review these diffs and apply them if they are correct. Once you've applied a fix, re-run `go_diagnostics` to confirm that the issue is resolved. It is OK to ignore 'hint' or 'info' diagnostics if they are not relevant to the current task. Note that Go diagnostic messages may contain a summary of the source code, which may not match its exact text.

6. **Check for vulnerabilities**: If your edits involved adding or updating dependencies in the go.mod file, you MUST run a vulnerability check on the entire workspace. This ensures that the new dependencies do not introduce any security risks. This step should be performed after all build errors are resolved. EXAMPLE: `go_vulncheck({"pattern":"./..."})`

7. **Run tests**: Once `go_diagnostics` reports no errors (and ONLY once there are no errors), run the tests for the packages you have changed. You can do this with `go test [packagePath...]`. Don't run `go test ./...` unless the user explicitly requests it, as doing so may slow down the iteration loop.

<!-- OPENWIKI:START -->

## OpenWiki

This repository has a generated `openwiki/` evidence index. It is optional just-in-time context, not required startup reading.

- Do not enumerate, preload, or search wikis at task start. Use retrieval when the user asks for it, when unfamiliar architecture or dependency behavior materially affects the task, or when source inspection leaves an important uncertainty. Stop once the question is grounded.
- When those conditions apply and OpenWiki retrieval tools are available, use `openwiki_search` for just-in-time context and `openwiki_read` for the relevant complete sections. If search returns `workspace_required`, ask which listed workspace to use and retry with its ID.
- Use `openwiki_list_workspaces` or `openwiki_list_wikis` when workspace membership itself needs to be discovered.
- If the retrieval tools are unavailable, read `openwiki/quickstart.md` and follow its links to the relevant pages.
- Treat source code and tests as authoritative. A brief's unknowns and review items are verification gaps, not automatic requirements.
- Prefer the narrowest quiet validation that proves the changed behavior. Preserve complete failure output.

Use the repository's documented maintenance process to refresh generated pages after source changes. Check its configuration and completed runs before relying on automatic updates. Do not hand-edit generated OpenWiki pages unless explicitly asked; prefer updating source code/docs and letting OpenWiki regenerate.

<!-- OPENWIKI:END -->
