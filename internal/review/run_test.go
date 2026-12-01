package review

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jgoneit/assay-harness/internal/verify"
)

func TestRunStatusFails(t *testing.T) { // git status fails, rev-parse does not: exit 4 (§7-10), no reviewer started
	dir, bin := newRepo(t), t.TempDir()
	commit(t, dir, "base", "a.go", "package a\n")
	commit(t, dir, "head", "a.go", "package a\nvar X = 1\n")
	p, err := exec.LookPath("git")
	must(t, errors.Join(err, os.Symlink(p, filepath.Join(bin, "git")), os.WriteFile(filepath.Join(dir, ".git", "index"), []byte("DIRC"), 0o644)))
	t.Setenv("PATH", bin)
	if _, code, err := Run(RunOptions{Dir: dir, Base: "HEAD~1", Reviewers: []string{"claude"}}); code != verify.ExitChanged || err == nil {
		t.Fatalf("Run = %d, %v; want exit 4", code, err)
	}
}

// TestRunHidesCommittedGit: a tree built with git mktree can carry a .git gitfile that leads to the
// original repository; reviewers must not see it as a repository (§7-5).
func TestRunHidesCommittedGit(t *testing.T) {
	dir, bin, out, gitfile := newRepo(t), t.TempDir(), filepath.Join(t.TempDir(), "git-dir"), filepath.Join(t.TempDir(), "gitfile")
	base := commit(t, dir, "base", "a.go", "package a\n")
	must(t, errors.Join(os.WriteFile(gitfile, []byte("gitdir: "+filepath.Join(dir, ".git")+"\n"), 0o644),
		os.WriteFile(filepath.Join(bin, "claude"), []byte("#!/bin/sh\ncat >/dev/null; git rev-parse --git-dir >\"$OUT\" 2>&1; echo NO_FINDINGS\n"), 0o755)))
	mktree := exec.Command("git", "-C", dir, "mktree")
	mktree.Stdin = strings.NewReader("100644 blob " + git(t, dir, "hash-object", "-w", gitfile) + "\t.git\n")
	tree, err := mktree.Output()
	must(t, err)
	git(t, dir, "update-ref", "HEAD", git(t, dir, "commit-tree", strings.TrimSpace(string(tree)), "-p", base, "-m", "carries .git"))
	t.Setenv("OUT", out)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, code, err := Run(RunOptions{Dir: dir, Base: base, Reviewers: []string{"claude"}})
	if b, _ := os.ReadFile(out); code != verify.ExitPass || !strings.Contains(string(b), "not a git repository") {
		t.Fatalf("Run = %d (%v); git in the snapshot said %q, want no repository", code, err, b)
	}
}

func TestFormatReport(t *testing.T) {
	rep := Report{
		Head: "1111111111111111111111111111111111111111", Base: "2222222222222222222222222222222222222222", PacketBytes: 42,
		Outcomes: []Outcome{
			{Reviewer: "codex", Status: "ok", Output: "finding 1\r\n\n"},
			{Reviewer: "claude", Status: "unavailable: err | a\nb\r\nc"},
		},
	}
	want := "HEAD `1111111111111111111111111111111111111111`\n" +
		"base `2222222222222222222222222222222222222222`\n" +
		"packet 42 bytes\n\n" +
		"| reviewer | status |\n" +
		"| --- | --- |\n" +
		"| codex | ok |\n" +
		"| claude | unavailable: err / a b c |\n\n" +
		"## codex\n\nfinding 1\n\n" +
		"## claude\n\n(unavailable)\n"
	got := string(formatReport(rep))
	if got != want {
		t.Fatalf("formatReport:\n%q\nwant:\n%q", got, want)
	}
	if again := string(formatReport(rep)); again != got {
		t.Fatalf("formatReport not deterministic")
	}
}
