package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func callRecentChanges(t *testing.T, repoPath string, args map[string]any) RecentChangesResult {
	t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	args["repo_path"] = repoPath
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := handleRecentChanges(context.Background(), req)
	if err != nil {
		t.Fatalf("handleRecentChanges error: %v", err)
	}
	if res.IsError {
		t.Fatalf("handleRecentChanges error: %s", resultText(res))
	}
	var got RecentChangesResult
	if err := json.Unmarshal([]byte(resultText(res)), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, resultText(res))
	}
	return got
}

func TestRecentChanges_DefaultCount(t *testing.T) {
	repo := createTempRepo(t, "c1", "c2", "c3")
	got := callRecentChanges(t, repo, nil)

	if len(got.Log) != 3 {
		t.Errorf("Log = %v, want 3 entries", got.Log)
	}
	if !strings.Contains(got.Log[0], "c3") {
		t.Errorf("Log[0] = %q, want c3 first (newest)", got.Log[0])
	}
}

func TestRecentChanges_LimitedCount(t *testing.T) {
	repo := createTempRepo(t, "c1", "c2", "c3", "c4", "c5", "c6")
	got := callRecentChanges(t, repo, map[string]any{"count": 3})

	if len(got.Log) != 3 {
		t.Fatalf("Log = %v, want 3 entries", got.Log)
	}
	if !strings.Contains(got.Log[0], "c6") {
		t.Errorf("Log[0] = %q, want c6 first", got.Log[0])
	}
}

func TestRecentChanges_DiffRange(t *testing.T) {
	repo := createTempRepo(t, "c1", "c2", "c3", "c4", "c5", "c6")
	got := callRecentChanges(t, repo, map[string]any{"diff_range": "HEAD~2"})

	if got.Diff == "" {
		t.Errorf("Diff empty, want diff of HEAD~2")
	}
	if !strings.Contains(got.Diff, "c5.txt") || !strings.Contains(got.Diff, "c6.txt") {
		t.Errorf("Diff missing expected file changes:\n%s", got.Diff)
	}
}

func TestRecentChanges_DiffRangeInvalidBestEffort(t *testing.T) {
	repo := createTempRepo(t, "c1")
	got := callRecentChanges(t, repo, map[string]any{"diff_range": "HEAD~5"})

	if len(got.Log) != 1 {
		t.Errorf("Log = %v, want 1", got.Log)
	}
	if got.Diff != "" {
		t.Errorf("Diff = %q, want empty (HEAD~5 invalid with 1 commit)", got.Diff)
	}
}

func TestRecentChanges_BlameFile(t *testing.T) {
	repo := createTempRepo(t, "c1", "c2")
	got := callRecentChanges(t, repo, map[string]any{"blame_file": "c1.txt"})

	if got.Blame == "" {
		t.Errorf("Blame empty, want blame output for c1.txt")
	}
	if !strings.Contains(got.Blame, "c1.txt") && !strings.Contains(got.Blame, "Test") {
		t.Errorf("Blame missing expected content:\n%s", got.Blame)
	}
}

func TestRecentChanges_BlameFileMissing(t *testing.T) {
	repo := createTempRepo(t, "c1")
	got := callRecentChanges(t, repo, map[string]any{"blame_file": "nonexistent.txt"})

	if got.Blame != "" {
		t.Errorf("Blame = %q, want empty for missing file", got.Blame)
	}
}
