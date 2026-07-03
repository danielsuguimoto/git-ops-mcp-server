package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func callCheckout(t *testing.T, repoPath, branch string) CheckoutResult {
	t.Helper()
	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"repo_path": repoPath, "branch": branch}
	res, err := handleCheckout(context.Background(), req)
	if err != nil {
		t.Fatalf("handleCheckout error: %v", err)
	}
	if res.IsError {
		t.Fatalf("handleCheckout error: %s", resultText(res))
	}
	var got CheckoutResult
	if err := json.Unmarshal([]byte(resultText(res)), &got); err != nil {
		t.Fatalf("unmarshal: %v\nraw: %s", err, resultText(res))
	}
	return got
}

func TestCheckout_ExistingBranch(t *testing.T) {
	repo := createTempRepo(t, "initial")
	git(t, repo, "branch", "feature/exists")

	got := callCheckout(t, repo, "feature/exists")

	if got.Branch != "feature/exists" {
		t.Errorf("Branch = %q, want feature/exists", got.Branch)
	}
	current := git(t, repo, "branch", "--show-current")
	if current != "feature/exists\n" {
		t.Errorf("actual current branch = %q, want feature/exists", current)
	}
	if got.PreviousBranch != "main" {
		t.Errorf("PreviousBranch = %q, want main", got.PreviousBranch)
	}
}

func TestCheckout_NonExistentBranch(t *testing.T) {
	repo := createTempRepo(t, "initial")

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"repo_path": repo, "branch": "feature/missing"}
	res, err := handleCheckout(context.Background(), req)
	if err != nil {
		t.Fatalf("handleCheckout error: %v", err)
	}
	if !res.IsError {
		t.Errorf("expected error for non-existent branch, got: %s", resultText(res))
	}
	current := git(t, repo, "branch", "--show-current")
	if current != "main\n" {
		t.Errorf("branch switched unexpectedly to %q", current)
	}
}

func TestCheckout_MissingBranchArg(t *testing.T) {
	repo := createTempRepo(t, "initial")

	req := mcp.CallToolRequest{}
	req.Params.Arguments = map[string]any{"repo_path": repo}
	res, err := handleCheckout(context.Background(), req)
	if err != nil {
		t.Fatalf("handleCheckout error: %v", err)
	}
	if !res.IsError {
		t.Errorf("expected error for missing branch arg, got: %s", resultText(res))
	}
}
