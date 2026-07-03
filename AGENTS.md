# git-ops-mcp-server

MCP server that aggregates the multi-call git workflows used across the agent skills into single business-level tool calls. Built with `github.com/mark3labs/mcp-go` over stdio transport.

## Build & Test

```bash
go build ./...          # build
go test ./...           # run all tests (integration tests shell out to git)
go vet ./...            # lint
go build -o git-ops-mcp . && ./git-ops-mcp   # run the stdio server
```

Tests create temporary git repositories via `git` on disk; `git` must be on PATH.

## Tools

| Tool | Mode | Replaces |
|---|---|---|
| `change_scan` | read | `branch --show-current` + `status --short` + `diff --stat` + `diff --cached --stat` + `log @{u}..HEAD --oneline` |
| `pr_diff` | read | `remote show origin` + `fetch origin <base>` + `log <base>..HEAD` + `diff --stat <base>...HEAD` + `diff <base>...HEAD` |
| `recent_changes` | read | `log --oneline -N` + `diff <range>` + `blame <file>` (best-effort) |
| `commit` | mutate | `add` + `commit -m` |
| `push` | mutate | `push` (auto `-u` retry on missing upstream) |
| `checkout` | mutate | `checkout <branch>` |
| `branch_create` | mutate | `pull origin <base>` + `checkout -b <name>` + `push -u origin <name>` |

All tools require a `repo_path` argument (absolute path to the repo root). This is enforced both in the MCP input schema (`required`) and at the handler level — calls without it return an error result. Mutating tools return structured JSON; the agent's permission layer gates them — the server does not enforce consent.

## Conventions

- No code comments.
- Conventional commit format: `<prefix>: <msg>`, lowercase, <50 chars, no co-authors/brand names.
- TDD: one test → one implementation per behavior. Tests exercise handlers through the public `handle*` signatures against temp git repos.
- Single `package main` layout; one file per tool (`<tool>.go` + `<tool>_test.go`), shared helpers in `git.go`, test fixtures in `test_helpers_test.go`.
