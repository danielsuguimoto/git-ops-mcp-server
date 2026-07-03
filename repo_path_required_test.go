package main

import (
	"context"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

func TestRepoPathRequired_AllTools(t *testing.T) {
	cases := []struct {
		name string
		fn   func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
	}{
		{"change_scan", handleChangeScan},
		{"pr_diff", handlePrDiff},
		{"recent_changes", handleRecentChanges},
		{"commit", handleCommit},
		{"push", handlePush},
		{"checkout", handleCheckout},
		{"branch_create", handleBranchCreate},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := mcp.CallToolRequest{}
			req.Params.Arguments = map[string]any{}
			res, err := c.fn(context.Background(), req)
			if err != nil {
				t.Fatalf("%s returned go error: %v", c.name, err)
			}
			if !res.IsError {
				t.Fatalf("%s: expected error result for missing repo_path, got: %s", c.name, resultText(res))
			}
			body := resultText(res)
			if !contains(body, "repo_path is required") {
				t.Errorf("%s: error body = %q, want it to mention repo_path is required", c.name, body)
			}
		})
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || (len(s) > 0 && containsStr(s, sub)))
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
