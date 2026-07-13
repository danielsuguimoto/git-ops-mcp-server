package main

import (
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	gitCommand = []string{"rtk", "git"}

	s := server.NewMCPServer(
		"git-ops",
		"0.1.0",
		server.WithToolCapabilities(false),
	)

	s.AddTool(mcp.NewTool("change_scan",
		mcp.WithDescription("Aggregate the current repo change state in one call: current branch, uncommitted status, staged/unstaged diff stats, and commits ahead of upstream. Replaces `git branch --show-current` + `git status --short` + `git diff --stat` + `git diff --cached --stat` + `git log @{u}..HEAD --oneline`."),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Absolute path to the git repository root (the project the agent is working on). Required."),
		),
	), handleChangeScan)

	s.AddTool(mcp.NewTool("pr_diff",
		mcp.WithDescription("Compute the pull-request diff against a base branch in one call: current branch, resolved base, commits ahead of base, file-level diff stats, and the full diff. Replaces `git remote show origin` + `git fetch origin <base>` + `git log <base>..HEAD` + `git diff --stat <base>...HEAD` + `git diff <base>...HEAD`. Uses three-dot diff syntax to exclude base-branch changes."),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Absolute path to the git repository root (the project the agent is working on). Required."),
		),
		mcp.WithString("base",
			mcp.Description("Base branch to diff against. If omitted, the default branch is detected from `origin`. An `origin/` prefix is stripped."),
		),
	), handlePrDiff)

	s.AddTool(mcp.NewTool("recent_changes",
		mcp.WithDescription("Gather recent history context in one call: recent commit log, a diff over a range, and an optional blame for a file. Replaces `git log --oneline -N` + `git diff <range>` + `git blame <file>`. The diff and blame are best-effort (empty if the range/file is invalid)."),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Absolute path to the git repository root (the project the agent is working on). Required."),
		),
		mcp.WithString("count",
			mcp.Description("Number of recent commits to list. Defaults to 20."),
		),
		mcp.WithString("diff_range",
			mcp.Description("Git revision range to diff, e.g. `HEAD~5`. Defaults to `HEAD~5`. Best-effort: empty when the range is invalid."),
		),
		mcp.WithString("blame_file",
			mcp.Description("Optional path (relative to repo root) to run `git blame` on. Omit to skip blame."),
		),
	), handleRecentChanges)

	s.AddTool(mcp.NewTool("commit",
		mcp.WithDescription("Stage and create a commit in one call. Replaces `git add` + `git commit -m`. Stages all changes by default, or a specific file list when provided. Returns the new commit hash and message."),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Absolute path to the git repository root (the project the agent is working on). Required."),
		),
		mcp.WithString("message",
			mcp.Required(),
			mcp.Description("Commit message (conventional format: `<prefix>: <subject>`)."),
		),
		mcp.WithArray("files",
			mcp.Description("Optional list of file paths to stage. If omitted, stages all changes (`git add -A`)."),
			mcp.Items(map[string]any{"type": "string"}),
		),
	), handleCommit)

	s.AddTool(mcp.NewTool("push",
		mcp.WithDescription("Push the current (or specified) branch to origin in one call. Replaces `git push`, with automatic `git push -u origin <branch>` retry when no upstream is set. Reports whether anything was pushed and the branch. The push target is omitted by default; request it with `include_target` when needed."),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Absolute path to the git repository root (the project the agent is working on). Required."),
		),
		mcp.WithString("branch",
			mcp.Description("Branch to push. Defaults to the current branch."),
		),
		mcp.WithBoolean("include_target",
			mcp.Description("Include the push target output in the result. Defaults to false."),
		),
	), handlePush)

	s.AddTool(mcp.NewTool("checkout",
		mcp.WithDescription("Switch to an existing branch in one call. Replaces `git checkout <branch>`. Returns the new branch and the previous branch name. Errors if the branch does not exist."),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Absolute path to the git repository root (the project the agent is working on). Required."),
		),
		mcp.WithString("branch",
			mcp.Required(),
			mcp.Description("Existing branch to switch to."),
		),
	), handleCheckout)

	s.AddTool(mcp.NewTool("branch_create",
		mcp.WithDescription("Create and switch to a new branch in one call. Replaces `git pull origin <base>` + `git checkout -b <name>` + `git push -u origin <name>`. Pulls the current branch first (best-effort), creates the branch, and publishes it to origin. If the branch name already exists, retries once with a `-2` suffix."),
		mcp.WithString("repo_path",
			mcp.Required(),
			mcp.Description("Absolute path to the git repository root (the project the agent is working on). Required."),
		),
		mcp.WithString("branch_name",
			mcp.Required(),
			mcp.Description("Full branch name to create, e.g. `feature/add-login`."),
		),
		mcp.WithBoolean("publish",
			mcp.Description("Push the new branch to origin with `-u`. Defaults to true."),
		),
	), handleBranchCreate)

	if err := server.ServeStdio(s); err != nil {
		fmt.Fprintf(os.Stderr, "git-ops server error: %v\n", err)
		os.Exit(1)
	}
}
