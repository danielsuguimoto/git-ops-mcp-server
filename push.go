package main

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

type PushResult struct {
	Pushed bool   `json:"pushed"`
	Branch string `json:"branch"`
	Target string `json:"target,omitempty"`
}

func handlePush(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dir, err := requireRepoPath(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	branch := argString(req, "branch")

	if branch == "" {
		b, err := runGit(dir, "branch", "--show-current")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		branch = trim(b)
	}

	out, err := runGitCombined(dir, "push")
	pushed := err == nil
	target := trim(out)

	if err != nil {
		if strings.Contains(out, "No upstream") || strings.Contains(out, "has no upstream") ||
			strings.Contains(out, "set-upstream") {
			out2, err2 := runGitCombined(dir, "push", "-u", "origin", branch)
			if err2 == nil {
				pushed = true
				target = trim(out2)
			}
		}
	}

	if pushed && strings.Contains(target, "Everything up-to-date") {
		pushed = false
	}

	includeTarget := false
	if v, ok := req.GetArguments()["include_target"]; ok {
		if b, ok := v.(bool); ok {
			includeTarget = b
		}
	}

	result := PushResult{Pushed: pushed, Branch: branch}
	if includeTarget {
		result.Target = target
	}
	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}
