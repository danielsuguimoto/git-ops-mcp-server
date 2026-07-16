package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func createTempRepo(t *testing.T, commits ...string) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "config", "user.email", "test@example.com")
	git(t, dir, "config", "user.name", "Test")
	git(t, dir, "config", "commit.gpgsign", "false")
	git(t, dir, "config", "status.showUntrackedFiles", "normal")
	for _, msg := range commits {
		writeFile(t, dir, msg+".txt", msg)
		git(t, dir, "add", "-A")
		git(t, dir, "commit", "-q", "-m", msg)
	}
	return dir
}

func createTempRepoWithRemote(t *testing.T, commits ...string) (string, string) {
	t.Helper()
	remote := t.TempDir()
	git(t, remote, "init", "-q", "--bare")
	local := createTempRepo(t, commits...)
	git(t, local, "remote", "add", "origin", remote)
	git(t, local, "branch", "-M", "main")
	git(t, local, "push", "-q", "-u", "origin", "main")
	runGitQuiet(t, remote, "symbolic-ref", "HEAD", "refs/heads/main")
	return local, remote
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %s\n%s", args, dir, err, out)
	}
	return string(out)
}

func runGitQuiet(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %s\n%s", args, dir, err, out)
	}
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func appendFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		t.Fatalf("append %s: %v", path, err)
	}
}
