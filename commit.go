package main

import (
	"context"
	"encoding/json"

	"github.com/mark3labs/mcp-go/mcp"
)

type CommitResult struct {
	Hash    string `json:"hash"`
	Message string `json:"message"`
}

func handleCommit(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dir, err := requireRepoPath(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	message := argString(req, "message")
	if message == "" {
		return mcp.NewToolResultError("message is required"), nil
	}

	files := argStringSlice(req, "files")
	if len(files) == 0 {
		if _, err := runGit(dir, "add", "-A"); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
	} else {
		args := append([]string{"add"}, files...)
		if _, err := runGit(dir, args...); err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
	}

	hash, err := runGit(dir, "commit", "-m", message)
	if err != nil {
		return mcp.NewToolResultError("commit failed: " + err.Error()), nil
	}

	resolvedHash := trim(hash)
	if revOut, rerr := runGit(dir, "rev-parse", "HEAD"); rerr == nil {
		resolvedHash = trim(revOut)
	}

	result := CommitResult{Hash: resolvedHash, Message: message}
	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}
