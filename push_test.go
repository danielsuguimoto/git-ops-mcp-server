package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func callPush(t *testing.T, repoPath string, args map[string]any) PushResult {
	t.Helper()
	raw := callPushRaw(t, repoPath, args)
	var got PushResult
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, raw)
	}
	return got
}

func callPushRaw(t *testing.T, repoPath string, args map[string]any) string {
	t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	args["repo_path"] = repoPath
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := handlePush(context.Background(), req)
	if err != nil {
		t.Fatalf("handlePush error: %v", err)
	}
	if res.IsError {
		t.Fatalf("handlePush error: %s", resultText(res))
	}
	return resultText(res)
}

func TestPush_WithUpstream(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "commit", "-q", "--allow-empty", "-m", "ahead")

	got := callPush(t, local, map[string]any{"include_target": true})

	if !got.Pushed {
		t.Errorf("Pushed = false, want true")
	}
	if got.Branch != "main" {
		t.Errorf("Branch = %q, want main", got.Branch)
	}
	if !strings.Contains(got.Target, "origin/main") && !strings.Contains(got.Target, "main") {
		t.Errorf("Target = %q, want origin/main", got.Target)
	}
}

func TestPush_TargetOmittedByDefault(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "commit", "-q", "--allow-empty", "-m", "ahead")

	raw := callPushRaw(t, local, nil)
	if strings.Contains(raw, "target") {
		t.Errorf("result %q contains target, want it omitted by default", raw)
	}
}

func TestPush_NoUpstreamAutoRetry(t *testing.T) {
	local, remote := createTempRepoWithRemote(t, "initial")
	git(t, local, "checkout", "-q", "-b", "feature/auto")
	git(t, local, "commit", "-q", "--allow-empty", "-m", "on feature")
	runGitQuiet(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")

	got := callPush(t, local, nil)

	if !got.Pushed {
		t.Errorf("Pushed = false, want true (auto -u retry)")
	}
	if got.Branch != "feature/auto" {
		t.Errorf("Branch = %q, want feature/auto", got.Branch)
	}
}

func TestPush_ExplicitBranch(t *testing.T) {
	local, remote := createTempRepoWithRemote(t, "initial")
	git(t, local, "checkout", "-q", "-b", "feature/explicit")
	git(t, local, "commit", "-q", "--allow-empty", "-m", "explicit")
	runGitQuiet(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")

	got := callPush(t, local, map[string]any{"branch": "feature/explicit"})

	if !got.Pushed {
		t.Errorf("Pushed = false, want true")
	}
	if got.Branch != "feature/explicit" {
		t.Errorf("Branch = %q, want feature/explicit", got.Branch)
	}
}

func TestPush_NothingToPush(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")

	got := callPush(t, local, nil)

	if got.Pushed {
		t.Errorf("Pushed = true, want false (nothing ahead)")
	}
}
