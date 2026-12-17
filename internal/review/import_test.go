package review

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jgoneit/assay-harness/internal/verify"
)

func writeJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.MarshalIndent(v, "", "  ")
	must(t, err)
	write(t, filepath.Dir(path), filepath.Base(path), string(b)+"\n")
}

func TestImportCleanReviewChain(t *testing.T) {
	dir := newRepo(t)
	base := commit(t, dir, "base", "a.go", "package a\n")
	c1 := commit(t, dir, "impl", "a.go", "package a\nvar X = 1\n")
	c2 := commit(t, dir, "fix", "a.go", "package a\nvar X = 2\n")
	t1 := git(t, dir, "rev-parse", c1+"^{tree}")
	t2 := git(t, dir, "rev-parse", c2+"^{tree}")

	rounds := t.TempDir()
	r1 := filepath.Join(rounds, "01-impl")
	r1b := filepath.Join(rounds, "01b-impl-retry")
	r2 := filepath.Join(rounds, "02-delta")

	// Round 1: agy-gemini completed with 1 finding; agy-claude failed then completed in rerun r1b.
	writeJSON(t, filepath.Join(r1, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": c1, "head_tree": t1, "packet_bytes": 500,
		"requested_reviewers": []string{"agy-claude", "agy-gemini"},
		"reviewers": map[string]any{
			"agy-claude": map[string]any{"status": "unavailable", "reason": "quota"},
			"agy-gemini": map[string]any{"status": "completed", "observed_model": "gemini-4-neon-high"},
		},
	})
	writeJSON(t, filepath.Join(r1, "findings.json"), []map[string]any{
		{"id": "agy-gemini-F1", "reviewer": "agy-gemini", "severity": "major", "link_kind": "rule", "introduced_by_change": "yes", "location": "a.go:2", "claim": "bug"},
	})
	// Undisposed finding must fail import with ExitFail (1).
	writeJSON(t, filepath.Join(r1b, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": c1, "head_tree": t1, "packet_bytes": 500,
		"requested_reviewers": []string{"agy-claude"},
		"reviewers": map[string]any{
			"agy-claude": map[string]any{"status": "completed", "observed_model": "claude-opus-5-5-high"},
		},
	})
	writeJSON(t, filepath.Join(r1b, "findings.json"), []any{})
	writeJSON(t, filepath.Join(r2, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "delta", "stage": "code",
		"base": c1, "head": c2, "head_tree": t2, "packet_bytes": 200,
		"requested_reviewers": []string{"agy-claude", "agy-gemini"},
		"reviewers": map[string]any{
			"agy-claude": map[string]any{"status": "completed", "observed_model": "claude-opus-5-5-high"},
			"agy-gemini": map[string]any{"status": "completed", "observed_model": "gemini-4-neon-high"},
		},
	})
	writeJSON(t, filepath.Join(r2, "findings.json"), []any{})

	if _, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{r1, r1b, r2}}); code != verify.ExitFail || err == nil || !strings.Contains(err.Error(), "undisposed finding agy-gemini-F1") {
		t.Fatalf("undisposed import = (%d, %v), want ExitFail", code, err)
	}

	// Dispose finding with fix commit c2 -> import succeeds and verify.ReviewState reports 최신.
	write(t, r1, "ledger.jsonl", `{"action":"disposition","finding":"agy-gemini-F1","disposition":"fix","commit":"`+c2+`","evidence":"fixed in c2"}`+"\n")
	rep, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{r1, r1b, r2}})
	if code != verify.ExitPass || err != nil || rep.Path == "" {
		t.Fatalf("valid import = (code %d, path %q, err %v)", code, rep.Path, err)
	}
	private, err := verify.PrivateDir(dir)
	must(t, err)
	if st := verify.ReviewState(private, t2, base); st != "최신" {
		t.Fatalf("ReviewState after import = %q, want 최신", st)
	}
	body, err := os.ReadFile(rep.Path)
	must(t, err)
	if !strings.Contains(string(body), "| agy-claude | ok |") || !strings.Contains(string(body), "| agy-gemini | ok |") || strings.Contains(string(body), rounds) {
		t.Fatalf("unexpected report body (or leaked temp path):\n%s", body)
	}
}

func TestSequentialRunMergesOutcomes(t *testing.T) {
	dir, bin := newRepo(t), t.TempDir()
	base := commit(t, dir, "base", "a.go", "package a\n")
	commit(t, dir, "head", "a.go", "package a\nvar X = 1\n")
	write(t, bin, "claude", "#!/bin/sh\ncat >/dev/null; echo CLAUDE_OK\n")
	write(t, bin, "codex", "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = -o ] && o=$2; shift; done; cat >/dev/null; echo CODEX_OK > \"$o\"\n")
	must(t, os.Chmod(filepath.Join(bin, "claude"), 0o755))
	must(t, os.Chmod(filepath.Join(bin, "codex"), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	rep1, code1, err1 := Run(RunOptions{Dir: dir, Base: base, Reviewers: []string{"claude"}})
	if code1 != verify.ExitPass || err1 != nil {
		t.Fatalf("first Run = (%d, %v)", code1, err1)
	}
	rep2, code2, err2 := Run(RunOptions{Dir: dir, Base: base, Reviewers: []string{"codex"}})
	if code2 != verify.ExitPass || err2 != nil || rep2.Path != rep1.Path {
		t.Fatalf("second Run = (%d, %v)", code2, err2)
	}
	body, err := os.ReadFile(rep2.Path)
	must(t, err)
	if !strings.Contains(string(body), "| claude | ok |") || !strings.Contains(string(body), "| codex | ok |") ||
		!strings.Contains(string(body), "CLAUDE_OK") || !strings.Contains(string(body), "CODEX_OK") {
		t.Fatalf("merged report missing prior reviewer:\n%s", body)
	}
}
