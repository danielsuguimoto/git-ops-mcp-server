package main

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

type PrDiffResult struct {
	CurrentBranch string   `json:"current_branch"`
	Base          string   `json:"base"`
	CommitsAhead  []string `json:"commits_ahead"`
	FileStats     []string `json:"file_stats"`
	FullDiff      string   `json:"full_diff"`
}

func handlePrDiff(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dir, err := requireRepoPath(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	base := argString(req, "base")

	currentBranch, err := runGit(dir, "branch", "--show-current")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	currentBranch = trim(currentBranch)

	if base == "" {
		detected, derr := detectDefaultBranch(dir)
		if derr != nil {
			return mcp.NewToolResultError("could not detect default branch: " + derr.Error()), nil
		}
		base = detected
	}
	base = strings.TrimPrefix(base, "origin/")

	remoteBase := "origin/" + base
	if _, ferr := runGit(dir, "fetch", "origin", base); ferr != nil {
		return mcp.NewToolResultError("fetch origin " + base + ": " + ferr.Error()), nil
	}

	logOut, _ := runGit(dir, "log", remoteBase+".."+currentBranch, "--oneline")
	statOut, _ := runGit(dir, "diff", "--stat", remoteBase+"..."+currentBranch)
	diffOut, _ := runGit(dir, "diff", remoteBase+"..."+currentBranch)

	result := PrDiffResult{
		CurrentBranch: currentBranch,
		Base:          base,
		CommitsAhead:  lines(logOut),
		FileStats:     lines(statOut),
		FullDiff:      trim(diffOut),
	}

	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}

func detectDefaultBranch(dir string) (string, error) {
	out, err := runGit(dir, "remote", "show", "origin")
	if err != nil {
		return "", err
	}
	for _, line := range lines(out) {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "HEAD branch:") {
			parts := strings.SplitN(trimmed, ":", 2)
			if len(parts) == 2 {
				b := strings.TrimSpace(parts[1])
				if b != "(unknown)" && b != "" {
					return b, nil
				}
			}
		}
	}
	return "", &gitError{cmd: "remote show origin", dir: dir, stderr: "no HEAD branch found"}
}
