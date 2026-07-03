# git-ops-mcp-server

An MCP (Model Context Protocol) server written in Go that aggregates the multi-call `git` workflows used
across the AI agent skills in `~/.agents/skills` into single business-level tool calls. Each tool replaces
a sequence of `git` invocations that the skills previously performed one command at a time, reducing round
trips and token overhead.

Built with [`github.com/mark3labs/mcp-go`](https://github.com/mark3labs/mcp-go) over stdio transport.

## Design principle: aggregate, not generic

This server exposes **no generic `git_run` pass-through**. Each tool encapsulates a specific, concrete
workflow derived from the skill files. The caller passes business-level inputs (branch name, commit
message, base branch) — never raw git flags or revision syntax it has to assemble. Tools are
self-documenting, type-safe, and map 1:1 to skill steps.

## Requirements

- Go 1.23+ (built/tested on Go 1.26)
- `git` on PATH
- `rtk` on PATH (the server shells out via `rtk git` instead of `git` directly, for token-efficient
  output handling by the host agent)

## Build

```bash
go build -o git-ops-mcp .
```

## Run

The server speaks MCP over stdio:

```bash
./git-ops-mcp
```

### Claude Code / Claude Desktop config

```json
{
  "mcpServers": {
    "git-ops": {
      "command": "/Users/Shared/Opensource/git-ops-mcp-server/git-ops-mcp"
    }
  }
}
```

## How it works

Every tool shells out to `rtk git` against the target repository and returns the combined output as an
MCP text result. Non-zero git exit codes are surfaced as MCP error results (`isError: true`) with the git
stderr message. Best-effort sub-steps (e.g. `git blame` on a missing file, `git pull` with no upstream)
return empty output instead of failing the whole call.

### Repository path (`repo_path`)

Every tool requires a `repo_path` string argument: the absolute path to the git repository root (the
project the agent is working on). The MCP server is launched once by the client and inherits the client's
working directory, which is usually **not** the project being operated on. Without `repo_path`, git
commands would run against the wrong repository (or none). Always pass `repo_path` set to the project
root.

## Tools (7)

> Every tool also requires a `repo_path` string param — see [Repository path](#repository-path-repo_path) above.

### Read tools

#### `change_scan`
- **Purpose**: Aggregate the current repo change state in one call: current branch, uncommitted status,
  staged/unstaged diff stats, and commits ahead of upstream.
- **Use case**: `change-scan` skill — the first step before any commit, branch, or PR workflow, to
  understand what is currently uncommitted and whether the branch is ahead of origin.
- **Replaces**: `git branch --show-current` + `git status --short` + `git diff --stat` +
  `git diff --cached --stat` + `git log @{u}..HEAD --oneline`.
- **Params**: `repo_path` (required)

#### `pr_diff`
- **Purpose**: Compute the pull-request diff against a base branch in one call: current branch, resolved
  base, commits ahead of base, file-level diff stats, and the full diff.
- **Use case**: `pr-fix` Step 4 / `pr-create` — understand the full set of changes a PR will contain
  before addressing review feedback or opening the PR.
- **Replaces**: `git remote show origin` + `git fetch origin <base>` + `git log <base>..HEAD` +
  `git diff --stat <base>...HEAD` + `git diff <base>...HEAD`. Uses three-dot diff syntax to exclude
  base-branch changes.
- **Params**: `repo_path` (required), `base` (default: detected from `origin`)

#### `recent_changes`
- **Purpose**: Gather recent history context in one call: recent commit log, a diff over a range, and an
  optional blame for a file.
- **Use case**: `recent-changes` skill — load recent project history before starting work, to ground
  decisions in what just changed. The diff and blame are best-effort (empty if the range/file is invalid).
- **Replaces**: `git log --oneline -N` + `git diff <range>` + `git blame <file>`.
- **Params**: `repo_path` (required), `count` (default: `20`), `diff_range` (default: `HEAD~5`),
  `blame_file` (optional)

### Mutating tools

> Mutating tools return structured JSON. The agent's permission layer gates them — the server does not
> enforce consent.

#### `commit`
- **Purpose**: Stage and create a commit in one call.
- **Use case**: `commit-and-push` skill Step 1 — stage and commit with a conventional-format message.
  Stages all changes by default, or a specific file list when provided.
- **Replaces**: `git add` + `git commit -m`. Returns the new commit hash and message.
- **Params**: `repo_path` (required), `message` (required, conventional format `<prefix>: <subject>`),
  `files` (optional list of paths; omit to stage all via `git add -A`)

#### `push`
- **Purpose**: Push the current (or specified) branch to origin in one call.
- **Use case**: `commit-and-push` skill Step 2 — publish local commits. Retries with
  `git push -u origin <branch>` when no upstream is set.
- **Replaces**: `git push`, with automatic `-u` retry on missing upstream. Reports whether anything was
  pushed and the push target.
- **Params**: `repo_path` (required), `branch` (default: current branch)

#### `checkout`
- **Purpose**: Switch to an existing branch in one call.
- **Use case**: `new-branch` / `ticket-dev` — switch back to a known branch. Errors if the branch does
  not exist (use `branch_create` to create a new one).
- **Replaces**: `git checkout <branch>`. Returns the new branch and the previous branch name.
- **Params**: `repo_path` (required), `branch` (required, must exist)

#### `branch_create`
- **Purpose**: Create and switch to a new branch in one call.
- **Use case**: `new-branch` skill — start isolated feature work. Pulls the current branch first
  (best-effort), creates the branch, and publishes it to origin. If the branch name already exists,
  retries once with a `-2` suffix.
- **Replaces**: `git pull origin <base>` + `git checkout -b <name>` + `git push -u origin <name>`.
- **Params**: `repo_path` (required), `branch_name` (required, e.g. `feature/add-login`),
  `publish` (default: `true`)

## Skill coverage map

| Skill | Tools used |
|-------|-----------|
| **change-scan** | `change_scan` |
| **recent-changes** | `recent_changes` |
| **commit-and-push** | `commit` (Step 1) → `push` (Step 2) |
| **new-branch** | `change_scan` (precondition) → `branch_create` |
| **pr-fix** | `pr_diff` (Step 4: load PR changes) |
| **pr-create** | `pr_diff` (detect changes to ship) |
| **ship-changes** | orchestrates `new-branch` → `commit-and-push` → `pr-create`; reaches git via `branch_create`, `commit`, `push` |
| **ticket-dev** | `checkout` (switch back to master) → `change_scan` → `commit` → `push` |

## Why no generic `git_run`

A generic `git_run` pass-through would violate the aggregate principle: it would require the caller to
know git flags, revision syntax, and multi-step sequencing — the exact knowledge the MCP server should
encapsulate. The 7 specific tools cover every git workflow found in the skill files, with business-level
inputs instead of CLI plumbing.

## Project layout

```
main.go                       entrypoint; starts stdio server, registers all tools
git.go                        git CLI runner (exec, exit-code/error handling, arg helpers)
change_scan.go                change_scan handler
pr_diff.go                    pr_diff handler
recent_changes.go             recent_changes handler
commit.go                     commit handler
push.go                       push handler
checkout.go                   checkout handler
branch_create.go              branch_create handler
test_helpers_test.go          shared test fixtures (temp git repos)
*_test.go                     per-tool tests (exercise handlers via public signatures)
```

Single `package main` layout; one file per tool (`<tool>.go` + `<tool>_test.go`), shared helpers in
`git.go`, test fixtures in `test_helpers_test.go`.

## Testing

Tests create temporary git repositories on disk via `git`; `git` must be on PATH.

```bash
go test ./...
go vet ./...
```

## Verifying

Quick smoke test against the running server:

```bash
printf '%s\n' \
'{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"t","version":"0.0.0"}}}' \
'{"jsonrpc":"2.0","method":"notifications/initialized"}' \
'{"jsonrpc":"2.0","id":2,"method":"tools/list"}' \
| ./git-ops-mcp
```

Test a tool against a local repo:

```bash
printf '%s\n' \
'{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"t","version":"0.0.0"}}}' \
'{"jsonrpc":"2.0","method":"notifications/initialized"}' \
'{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"change_scan","arguments":{"repo_path":"/Users/Shared/Opensource/git-ops-mcp-server"}}}' \
| ./git-ops-mcp
```
