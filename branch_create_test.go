package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func callBranchCreate(t *testing.T, repoPath, name string, args map[string]any) BranchCreateResult {
	t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	args["repo_path"] = repoPath
	args["branch_name"] = name
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	res, err := handleBranchCreate(context.Background(), req)
	if err != nil {
		t.Fatalf("handleBranchCreate error: %v", err)
	}
	if res.IsError {
		t.Fatalf("handleBranchCreate error: %s", resultText(res))
	}
	var got BranchCreateResult
	if err := json.Unmarshal([]byte(resultText(res)), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, resultText(res))
	}
	return got
}

func TestBranchCreate_NewBranch(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")

	got := callBranchCreate(t, local, "feature/new", nil)

	if got.Branch != "feature/new" {
		t.Errorf("Branch = %q, want feature/new", got.Branch)
	}
	if got.From != "main" {
		t.Errorf("From = %q, want main", got.From)
	}
	if !got.Published {
		t.Errorf("Published = false, want true")
	}
	current := git(t, local, "branch", "--show-current")
	if current != "feature/new\n" {
		t.Errorf("current branch = %q, want feature/new", current)
	}
}

func TestBranchCreate_ExistingBranchRetriesWithSuffix(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")
	git(t, local, "branch", "feature/exists")

	got := callBranchCreate(t, local, "feature/exists", nil)

	if got.Branch != "feature/exists-2" {
		t.Errorf("Branch = %q, want feature/exists-2", got.Branch)
	}
	current := git(t, local, "branch", "--show-current")
	if current != "feature/exists-2\n" {
		t.Errorf("current branch = %q, want feature/exists-2", current)
	}
}

func TestBranchCreate_NoPublish(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")

	got := callBranchCreate(t, local, "feature/local", map[string]any{"publish": false})

	if got.Published {
		t.Errorf("Published = true, want false")
	}
	if got.Branch != "feature/local" {
		t.Errorf("Branch = %q, want feature/local", got.Branch)
	}
}

func TestBranchCreate_MissingName(t *testing.T) {
	local, _ := createTempRepoWithRemote(t, "initial")

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"repo_path": local}
	res, err := handleBranchCreate(context.Background(), req)
	if err != nil {
		t.Fatalf("handleBranchCreate error: %v", err)
	}
	if !res.IsError {
		t.Errorf("expected error for missing branch_name, got: %s", resultText(res))
	}
}
