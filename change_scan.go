package main

import (
	"context"
	"encoding/json"

	"github.com/mark3labs/mcp-go/mcp"
)

type ChangeScanResult struct {
	Branch       string   `json:"branch"`
	Status       []string `json:"status"`
	StagedStat   []string `json:"staged_stat"`
	UnstagedStat []string `json:"unstaged_stat"`
	AheadCommits []string `json:"ahead_commits"`
	HasUpstream  bool     `json:"has_upstream"`
}

func handleChangeScan(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	dir, err := requireRepoPath(req)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	branch, err := runGit(dir, "branch", "--show-current")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	status, err := runGit(dir, "status", "--short")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	stagedStat, err := runGit(dir, "diff", "--cached", "--stat")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	unstagedStat, err := runGit(dir, "diff", "--stat")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	untracked, err := runGit(dir, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	aheadRaw, aheadErr := runGit(dir, "log", "@{u}..HEAD", "--oneline")
	hasUpstream := aheadErr == nil

	unstaged := lines(unstagedStat)
	for _, f := range lines(untracked) {
		unstaged = append(unstaged, f+" (untracked)")
	}

	result := ChangeScanResult{
		Branch:       trim(branch),
		Status:       lines(status),
		StagedStat:   lines(stagedStat),
		UnstagedStat: unstaged,
		AheadCommits: lines(aheadRaw),
		HasUpstream:  hasUpstream,
	}

	data, err := json.Marshal(result)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(string(data)), nil
}

func trim(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == ' ') {
		s = s[:len(s)-1]
	}
	return s
}
