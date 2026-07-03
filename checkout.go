package main

import (
	"context"
	"encoding/json"

	"github.com/mark3labs/mcp-go/mcp"
)

type CheckoutResult struct {
	Branch         string `json:"branch"`
	PreviousBranch string `json:"previous_branch"`
}

func handleCheckout(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dir, err := requireRepoPath(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	branch := argString(req, "branch")
	if branch == "" {
		return mcp.NewToolResultError("branch is required"), nil
	}

	prev, _ := runGit(dir, "branch", "--show-current")

	if _, err := runGit(dir, "checkout", branch); err != nil {
		return mcp.NewToolResultError("checkout failed: " + err.Error()), nil
	}

	result := CheckoutResult{Branch: branch, PreviousBranch: trim(prev)}
	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}
