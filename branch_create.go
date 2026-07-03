package main

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

type BranchCreateResult struct {
	Branch    string `json:"branch"`
	From      string `json:"from"`
	Published bool   `json:"published"`
}

func handleBranchCreate(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dir, err := requireRepoPath(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name := argString(req, "branch_name")
	if name == "" {
		return mcp.NewToolResultError("branch_name is required"), nil
	}
	publish := true
	if v, ok := req.GetArguments()["publish"]; ok {
		if b, ok := v.(bool); ok {
			publish = b
		}
	}

	from, _ := runGit(dir, "branch", "--show-current")
	fromBranch := trim(from)

	runGitBestEffort(dir, "pull", "origin", fromBranch)

	finalName := name
	if _, err := runGit(dir, "checkout", "-b", finalName); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			finalName = name + "-2"
			if _, err2 := runGit(dir, "checkout", "-b", finalName); err2 != nil {
				return mcp.NewToolResultError("branch create failed: " + err2.Error()), nil
			}
		} else {
			return mcp.NewToolResultError("branch create failed: " + err.Error()), nil
		}
	}

	published := false
	if publish {
		_, perr := runGitCombined(dir, "push", "-u", "origin", finalName)
		published = perr == nil
	}

	result := BranchCreateResult{Branch: finalName, From: fromBranch, Published: published}
	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}
