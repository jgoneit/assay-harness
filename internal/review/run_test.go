package review

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

func TestFormatReport(t *testing.T) {
	rep := Report{
		Head: "1111111111111111111111111111111111111111", Base: "2222222222222222222222222222222222222222", PacketBytes: 42,
		Outcomes: []Outcome{
			{Reviewer: "codex", Status: "ok", Output: "finding 1\n\n"},
			{Reviewer: "claude", Status: "unavailable: err | a\nb\r\nc"},
			{Reviewer: "agy", Status: "ok", Output: "NO_FINDINGS"},
		},
	}
	want := "HEAD `1111111111111111111111111111111111111111`\n" +
		"base `2222222222222222222222222222222222222222`\n" +
		"packet 42 bytes\n\n" +
		"| reviewer | status |\n" +
		"| --- | --- |\n" +
		"| codex | ok |\n" +
		"| claude | unavailable: err / a b c |\n" +
		"| agy | ok |\n\n" +
		"## codex\n\nfinding 1\n\n" +
		"## claude\n\n(unavailable)\n\n" +
		"## agy\n\nNO_FINDINGS\n"
	got := string(formatReport(rep))
	if got != want {
		t.Fatalf("formatReport:\n%q\nwant:\n%q", got, want)
	}
	if again := string(formatReport(rep)); again != got {
		t.Fatalf("formatReport not deterministic")
	}
}
