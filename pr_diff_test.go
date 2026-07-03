package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func callPrDiff(t *testing.T, repoPath, base string) PrDiffResult {
	t.Helper()
	req := mcp.CallToolRequest{}
	args := map[string]any{"repo_path": repoPath}
	if base != "" {
		args["base"] = base
	}
	req.Params.Arguments = args
	res, err := handlePrDiff(context.Background(), req)
	if err != nil {
		t.Fatalf("handlePrDiff error: %v", err)
	}
	if res.IsError {
		t.Fatalf("handlePrDiff error: %s", resultText(res))
	}
	var got PrDiffResult
	if err := json.Unmarshal([]byte(resultText(res)), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, resultText(res))
	}
	return got
}

func TestPrDiff_DetectsDefaultBase(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "checkout", "-q", "-b", "feature/x")
	writeFile(t, local, "feature.txt", "feature work")
	git(t, local, "add", "-A")
	git(t, local, "commit", "-q", "-m", "feat: add feature file")
	git(t, local, "push", "-q", "-u", "origin", "feature/x")

	got := callPrDiff(t, local, "")

	if got.CurrentBranch != "feature/x" {
		t.Errorf("CurrentBranch = %q, want feature/x", got.CurrentBranch)
	}
	if got.Base != "main" {
		t.Errorf("Base = %q, want main (detected)", got.Base)
	}
	if len(got.CommitsAhead) != 1 {
		t.Fatalf("CommitsAhead = %v, want 1", got.CommitsAhead)
	}
	if !strings.Contains(got.CommitsAhead[0], "feat: add feature file") {
		t.Errorf("CommitsAhead[0] = %q, want feature commit", got.CommitsAhead[0])
	}
	if len(got.FileStats) == 0 {
		t.Errorf("FileStats empty, want diff stat")
	}
	if !strings.Contains(got.FullDiff, "feature.txt") {
		t.Errorf("FullDiff missing feature.txt:\n%s", got.FullDiff)
	}
}

func TestPrDiff_ExplicitBase(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "checkout", "-q", "-b", "feature/y")
	writeFile(t, local, "y.txt", "y")
	git(t, local, "add", "-A")
	git(t, local, "commit", "-q", "-m", "feat: add y")
	git(t, local, "push", "-q", "-u", "origin", "feature/y")

	got := callPrDiff(t, local, "main")

	if got.Base != "main" {
		t.Errorf("Base = %q, want main", got.Base)
	}
	if len(got.CommitsAhead) != 1 {
		t.Fatalf("CommitsAhead = %v, want 1", got.CommitsAhead)
	}
}

func TestPrDiff_StripsOriginPrefix(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "checkout", "-q", "-b", "feature/z")
	writeFile(t, local, "z.txt", "z")
	git(t, local, "add", "-A")
	git(t, local, "commit", "-q", "-m", "feat: add z")
	git(t, local, "push", "-q", "-u", "origin", "feature/z")

	got := callPrDiff(t, local, "origin/main")

	if got.Base != "main" {
		t.Errorf("Base = %q, want main (origin/ stripped)", got.Base)
	}
}

func TestPrDiff_NoChanges(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "checkout", "-q", "-b", "feature/empty")
	git(t, local, "push", "-q", "-u", "origin", "feature/empty")

	got := callPrDiff(t, local, "main")

	if len(got.CommitsAhead) != 0 {
		t.Errorf("CommitsAhead = %v, want empty", got.CommitsAhead)
	}
	if len(got.FileStats) != 0 {
		t.Errorf("FileStats = %v, want empty", got.FileStats)
	}
	if got.FullDiff != "" {
		t.Errorf("FullDiff = %q, want empty", got.FullDiff)
	}
}
