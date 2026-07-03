package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func callCommit(t *testing.T, repoPath, message string, files []string) CommitResult {
	t.Helper()
	args := map[string]any{"repo_path": repoPath, "message": message}
	if len(files) > 0 {
		args["files"] = files
	}
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := handleCommit(context.Background(), req)
	if err != nil {
		t.Fatalf("handleCommit error: %v", err)
	}
	if res.IsError {
		t.Fatalf("handleCommit error: %s", resultText(res))
	}
	var got CommitResult
	if err := json.Unmarshal([]byte(resultText(res)), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, resultText(res))
	}
	return got
}

func TestCommit_AllChanges(t *testing.T) {
	repo := createTempRepo(t, "initial")
	writeFile(t, repo, "a.txt", "a")
	writeFile(t, repo, "b.txt", "b")

	got := callCommit(t, repo, "feat: add a and b", nil)

	if got.Hash == "" {
		t.Errorf("Hash empty, want commit hash")
	}
	if got.Message != "feat: add a and b" {
		t.Errorf("Message = %q, want feat: add a and b", got.Message)
	}
	logOut := git(t, repo, "log", "--oneline", "-1")
	if !strings.Contains(logOut, "feat: add a and b") {
		t.Errorf("git log = %q, want commit present", logOut)
	}
	statusOut := git(t, repo, "status", "--short")
	if strings.TrimSpace(statusOut) != "" {
		t.Errorf("status after commit = %q, want clean", statusOut)
	}
}

func TestCommit_SpecificFiles(t *testing.T) {
	repo := createTempRepo(t, "initial")
	writeFile(t, repo, "a.txt", "a")
	writeFile(t, repo, "b.txt", "b")

	got := callCommit(t, repo, "feat: add a only", []string{"a.txt"})

	if got.Hash == "" {
		t.Errorf("Hash empty")
	}
	statusOut := git(t, repo, "status", "--short")
	if !strings.Contains(statusOut, "b.txt") {
		t.Errorf("status after partial commit = %q, want b.txt still uncommitted", statusOut)
	}
	if strings.Contains(statusOut, "a.txt") {
		t.Errorf("a.txt should be committed, status = %q", statusOut)
	}
}

func TestCommit_NothingToCommit(t *testing.T) {
	repo := createTempRepo(t, "initial")

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"repo_path": repo, "message": "feat: nothing"}
	res, err := handleCommit(context.Background(), req)
	if err != nil {
		t.Fatalf("handleCommit error: %v", err)
	}
	if !res.IsError {
		t.Errorf("expected error result for nothing to commit, got: %s", resultText(res))
	}
}

func TestCommit_MissingMessage(t *testing.T) {
	repo := createTempRepo(t, "initial")
	writeFile(t, repo, "a.txt", "a")

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"repo_path": repo}
	res, err := handleCommit(context.Background(), req)
	if err != nil {
		t.Fatalf("handleCommit error: %v", err)
	}
	if !res.IsError {
		t.Errorf("expected error for missing message, got: %s", resultText(res))
	}
}
