package main

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/mark3labs/mcp-go/mcp"
)

type RecentChangesResult struct {
	Log   []string `json:"log"`
	Diff  string   `json:"diff"`
	Blame string   `json:"blame,omitempty"`
}

func handleRecentChanges(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dir, err := requireRepoPath(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	count := argInt(req, "count", 20)
	if count <= 0 {
		count = 20
	}
	diffRange := argString(req, "diff_range")
	if diffRange == "" {
		diffRange = "HEAD~5"
	}
	blameFile := argString(req, "blame_file")

	logOut, err := runGit(dir, "log", "--oneline", "-"+strconv.Itoa(count))
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	diffOut := runGitBestEffort(dir, "diff", diffRange)

	result := RecentChangesResult{
		Log:  lines(logOut),
		Diff: trim(diffOut),
	}

	if blameFile != "" {
		blameOut := runGitBestEffort(dir, "blame", blameFile)
		result.Blame = trim(blameOut)
	}

	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}
