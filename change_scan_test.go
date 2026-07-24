package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func callChangeScan(t *testing.T, repoPath string) ChangeScanResult {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"repo_path": repoPath}
	res, err := handleChangeScan(context.Background(), req)
	if err != nil {
		t.Fatalf("handleChangeScan error: %v", err)
	}
	if res.IsError {
		t.Fatalf("handleChangeScan returned error: %s", resultText(res))
	}
	var got ChangeScanResult
	if err := json.Unmarshal([]byte(resultText(res)), &got); err != nil {
		t.Fatalf("unmarshal result: %v\nraw: %s", err, resultText(res))
	}
	return got
}

func TestChangeScan_CleanRepo(t *testing.T) {
	repo := createTempRepo(t, "initial")
	got := callChangeScan(t, repo)

	if got.Branch != "main" {
		t.Errorf("Branch = %q, want %q", got.Branch, "main")
	}
	if len(got.Status) != 0 {
		t.Errorf("Status = %v, want empty", got.Status)
	}
	if len(got.StagedStat) != 0 {
		t.Errorf("StagedStat = %v, want empty", got.StagedStat)
	}
	if len(got.UnstagedStat) != 0 {
		t.Errorf("UnstagedStat = %v, want empty", got.UnstagedStat)
	}
	if len(got.AheadCommits) != 0 {
		t.Errorf("AheadCommits = %v, want empty", got.AheadCommits)
	}
	if got.HasUpstream {
		t.Errorf("HasUpstream = true, want false (no remote)")
	}
}

func TestChangeScan_UncommittedChanges(t *testing.T) {
	repo := createTempRepo(t, "initial")
	writeFile(t, repo, "new.txt", "new")
	appendFile(t, repo, "initial.txt", "initial")

	got := callChangeScan(t, repo)

	if got.Branch != "main" {
		t.Errorf("Branch = %q, want main", got.Branch)
	}
	if len(got.Status) != 2 {
		t.Fatalf("Status = %v, want 2 entries", got.Status)
	}
	hasUntracked := false
	hasModified := false
	for _, s := range got.Status {
		if strings.HasPrefix(s, "??") {
			hasUntracked = true
		}
		if strings.HasPrefix(s, " M") {
			hasModified = true
		}
	}
	if !hasUntracked {
		t.Errorf("Status missing untracked entry: %v", got.Status)
	}
	if !hasModified {
		t.Errorf("Status missing modified entry: %v", got.Status)
	}
	if len(got.UnstagedStat) == 0 {
		t.Errorf("UnstagedStat empty, want diff stat for modified file")
	}
	if len(got.StagedStat) != 0 {
		t.Errorf("StagedStat = %v, want empty (nothing staged)", got.StagedStat)
	}
}

func TestChangeScan_UntrackedFileInUnstagedStat(t *testing.T) {
	repo := createTempRepo(t, "initial")
	writeFile(t, repo, "untracked.txt", "fresh content")

	got := callChangeScan(t, repo)

	found := false
	for _, s := range got.UnstagedStat {
		if strings.Contains(s, "untracked.txt") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("UnstagedStat = %v, want entry for untracked file", got.UnstagedStat)
	}
}

func TestChangeScan_StagedChanges(t *testing.T) {
	repo := createTempRepo(t, "initial")
	writeFile(t, repo, "staged.txt", "staged")
	git(t, repo, "add", "staged.txt")

	got := callChangeScan(t, repo)

	if len(got.Status) != 1 {
		t.Fatalf("Status = %v, want 1 entry", got.Status)
	}
	if !strings.HasPrefix(got.Status[0], "A") {
		t.Errorf("Status[0] = %q, want staged add", got.Status[0])
	}
	if len(got.StagedStat) == 0 {
		t.Errorf("StagedStat empty, want diff stat for staged file")
	}
}

func TestChangeScan_AheadCommits(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "commit", "-q", "--allow-empty", "-m", "ahead1")
	git(t, local, "commit", "-q", "--allow-empty", "-m", "ahead2")

	got := callChangeScan(t, local)

	if !got.HasUpstream {
		t.Errorf("HasUpstream = false, want true")
	}
	if len(got.AheadCommits) != 2 {
		t.Fatalf("AheadCommits = %v, want 2", got.AheadCommits)
	}
	if !strings.Contains(got.AheadCommits[0], "ahead2") {
		t.Errorf("AheadCommits[0] = %q, want ahead2 first (newest)", got.AheadCommits[0])
	}
}
