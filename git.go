package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
)

type gitError struct {
	cmd    string
	dir    string
	stderr string
	exit   int
}

func (e *gitError) Error() string {
	return fmt.Sprintf("git %s in %s: %s", e.cmd, e.dir, e.stderr)
}

var gitCommand = []string{"git"}

func newGitCmd(dir string, args ...string) *exec.Cmd {
	return exec.Command(gitCommand[0], append(append([]string{}, gitCommand[1:]...), args...)...)
}

func runGit(dir string, args ...string) (string, error) {
	cmd := newGitCmd(dir, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return stdout.String(), &gitError{
				cmd:    strings.Join(args, " "),
				dir:    dir,
				stderr: stderr.String(),
				exit:   ee.ExitCode(),
			}
		}
		return stdout.String(), err
	}
	return stdout.String(), nil
}

func runGitBestEffort(dir string, args ...string) string {
	out, _ := runGit(dir, args...)
	return strings.TrimRight(out, "\n")
}

func runGitCombined(dir string, args ...string) (string, error) {
	cmd := newGitCmd(dir, args...)
	cmd.Dir = dir
	var combined bytes.Buffer
	cmd.Stdout = &combined
	cmd.Stderr = &combined
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return combined.String(), &gitError{
				cmd:    strings.Join(args, " "),
				dir:    dir,
				stderr: combined.String(),
				exit:   ee.ExitCode(),
			}
		}
		return combined.String(), err
	}
	return combined.String(), nil
}

func lines(s string) []string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func requireRepoPath(req mcp.CallToolRequest) (string, error) {
	p := argString(req, "repo_path")
	if p == "" {
		return "", fmt.Errorf("repo_path is required")
	}
	return p, nil
}

func argString(req mcp.CallToolRequest, key string) string {
	args := req.GetArguments()
	if v, ok := args[key].(string); ok {
		return v
	}
	return ""
}

func argBool(req mcp.CallToolRequest, key string) bool {
	args := req.GetArguments()
	if v, ok := args[key].(bool); ok {
		return v
	}
	return false
}

func argInt(req mcp.CallToolRequest, key string, def int) int {
	args := req.GetArguments()
	switch v := args[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func argStringSlice(req mcp.CallToolRequest, key string) []string {
	args := req.GetArguments()
	switch v := args[key].(type) {
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	case []string:
		return v
	}
	return nil
}

func resultText(res *mcp.CallToolResult) string {
	if len(res.Content) == 0 {
		return ""
	}
	if tc, ok := res.Content[0].(mcp.TextContent); ok {
		return tc.Text
	}
	return ""
}
