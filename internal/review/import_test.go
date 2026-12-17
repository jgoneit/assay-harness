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
	write(t, bin, "claude", "#!/bin/sh\ncat >/dev/null\nprintf '## [high] Missing auth\\n\\nScenario details.\\n\\n## Ruled out\\n\\n- Checked a.go:1\\n'\n")
	write(t, bin, "codex", "#!/bin/sh\nwhile [ $# -gt 0 ]; do [ \"$1\" = -o ] && o=$2; shift; done\ncat >/dev/null\nprintf 'NO_FINDINGS\\n\\n## Ruled out\\n\\n- Verified a.go:2\\n' > \"$o\"\n")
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
	s := string(body)
	for _, want := range []string{
		"| claude | ok |", "| codex | ok |",
		"## [high] Missing auth", "Scenario details.", "- Checked a.go:1",
		"NO_FINDINGS", "- Verified a.go:2",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("merged report missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "(unavailable)") {
		t.Fatalf("merged report wiped prior body:\n%s", s)
	}
}

func TestImportRejectsSelfFixUnwaivedReviewerZeroDiffAndScrubsPaths(t *testing.T) {
	dir := newRepo(t)
	base := commit(t, dir, "base", "a.go", "package a\n")
	c1 := commit(t, dir, "impl", "a.go", "package a\nvar X = 1\n")
	t1 := git(t, dir, "rev-parse", c1+"^{tree}")

	// F2: fix pointing to the reviewed commit itself (c1) must be rejected.
	rSelf := t.TempDir()
	writeJSON(t, filepath.Join(rSelf, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": c1, "head_tree": t1,
		"requested_reviewers": []string{"agy-gemini"},
		"reviewers":           map[string]any{"agy-gemini": map[string]any{"status": "completed"}},
	})
	writeJSON(t, filepath.Join(rSelf, "findings.json"), []map[string]any{
		{"id": "agy-gemini-F1", "reviewer": "agy-gemini", "severity": "blocker", "link_kind": "rule", "introduced_by_change": "yes"},
	})
	write(t, rSelf, "ledger.jsonl", `{"action":"disposition","finding":"agy-gemini-F1","disposition":"fix","commit":"`+c1+`","evidence":"self"}`+"\n")
	if _, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{rSelf}}); code != verify.ExitFail || err == nil || !strings.Contains(err.Error(), "reviewed commit itself") {
		t.Fatalf("self-fix import = (%d, %v), want ExitFail", code, err)
	}

	// F3a: reviewer present in reviewers map with failed status but omitted from requested_reviewers must fail.
	rOmitted := t.TempDir()
	writeJSON(t, filepath.Join(rOmitted, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": c1, "head_tree": t1,
		"requested_reviewers": []string{"agy-gemini"},
		"reviewers": map[string]any{
			"agy-claude": map[string]any{"status": "error", "reason": "boom"},
			"agy-gemini": map[string]any{"status": "completed"},
		},
	})
	writeJSON(t, filepath.Join(rOmitted, "findings.json"), []any{})
	if _, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{rOmitted}}); code != verify.ExitFail || err == nil || !strings.Contains(err.Error(), "agy-claude") {
		t.Fatalf("omitted failed reviewer = (%d, %v), want ExitFail", code, err)
	}

	// F3b: zero-diff code round (base == head) in chain must be rejected.
	rZero1, rZero2 := t.TempDir(), t.TempDir()
	writeJSON(t, filepath.Join(rZero1, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": base,
		"requested_reviewers": []string{"agy-gemini"},
		"reviewers":           map[string]any{"agy-gemini": map[string]any{"status": "completed"}},
	})
	writeJSON(t, filepath.Join(rZero1, "findings.json"), []any{})
	writeJSON(t, filepath.Join(rZero2, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "delta", "stage": "code",
		"base": base, "head": c1, "head_tree": t1,
		"requested_reviewers": []string{"agy-gemini"},
		"reviewers":           map[string]any{"agy-gemini": map[string]any{"status": "completed"}},
	})
	writeJSON(t, filepath.Join(rZero2, "findings.json"), []any{})
	if _, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{rZero1, rZero2}}); code != verify.ExitFail || err == nil || !strings.Contains(err.Error(), "zero-diff") {
		t.Fatalf("zero-diff round = (%d, %v), want ExitFail", code, err)
	}

	// F5 + delta F3 + round 3 F1/F2: free-form waive reasons and unsafe model paths never reach the imported report.
	rScrub := t.TempDir()
	writeJSON(t, filepath.Join(rScrub, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": c1, "head_tree": t1,
		"requested_reviewers": []string{"agy-claude", "agy-gemini"},
		"reviewers": map[string]any{
			"agy-claude": map[string]any{"status": "unavailable"},
			"agy-gemini": map[string]any{"status": "completed", "observed_model": "/Volumes/dev/model-a"},
		},
	})
	writeJSON(t, filepath.Join(rScrub, "findings.json"), []any{})
	write(t, rScrub, "ledger.jsonl", `{"action":"waive","reviewer":"agy-claude","reason":"missing binary `+"`/Users/alice/.local/bin/claude`"+` file:///Users/Mary Jane Doe/bin/x /Volumes/alice-ssd/bin/y"}`+"\n")
	rep, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{rScrub}})
	if code != verify.ExitPass || err != nil {
		t.Fatalf("waived import = (%d, %v)", code, err)
	}
	b, err := os.ReadFile(rep.Path)
	must(t, err)
	sb := string(b)
	for _, leaked := range []string{"/Users/alice", "Mary Jane Doe", "/Volumes/alice-ssd", "/Volumes/dev", "file://"} {
		if strings.Contains(sb, leaked) {
			t.Fatalf("report leaked %q:\n%s", leaked, sb)
		}
	}
	if !strings.Contains(sb, "| agy-claude | waived |") {
		t.Fatalf("expected structured waived status in report:\n%s", sb)
	}

	// Delta F1: fix c2 followed by revert c3 back to c1's tree (delta c1..c3 has zero tree diff) must be rejected.
	c2 := commit(t, dir, "fix", "a.go", "package a\nvar X = 2\n")
	c3 := commit(t, dir, "revert", "a.go", "package a\nvar X = 1\n")
	rRev1, rRev2 := t.TempDir(), t.TempDir()
	writeJSON(t, filepath.Join(rRev1, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": c1, "head_tree": t1,
		"requested_reviewers": []string{"agy-gemini"},
		"reviewers":           map[string]any{"agy-gemini": map[string]any{"status": "completed"}},
	})
	writeJSON(t, filepath.Join(rRev1, "findings.json"), []map[string]any{
		{"id": "agy-gemini-F1", "reviewer": "agy-gemini", "severity": "blocker", "link_kind": "rule", "introduced_by_change": "yes"},
	})
	write(t, rRev1, "ledger.jsonl", `{"action":"disposition","finding":"agy-gemini-F1","disposition":"fix","commit":"`+c2+`","evidence":"fixed"}`+"\n")
	writeJSON(t, filepath.Join(rRev2, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "delta", "stage": "code",
		"base": c1, "head": c3, "head_tree": t1,
		"requested_reviewers": []string{"agy-gemini"},
		"reviewers":           map[string]any{"agy-gemini": map[string]any{"status": "completed"}},
	})
	writeJSON(t, filepath.Join(rRev2, "findings.json"), []any{})
	if _, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{rRev1, rRev2}}); code != verify.ExitFail || err == nil || !strings.Contains(err.Error(), "zero tree diff") {
		t.Fatalf("reverted zero-tree-diff delta = (%d, %v), want ExitFail", code, err)
	}
}

func TestImportSurfacesDisputedFindingsAndScrubsUnverifiedLocations(t *testing.T) {
	dir := newRepo(t)
	base := commit(t, dir, "base", "a.go", "package a\n")
	c1 := commit(t, dir, "impl", "a.go", "package a\nvar X = 1\n")
	t1 := git(t, dir, "rev-parse", c1+"^{tree}")

	r1 := t.TempDir()
	writeJSON(t, filepath.Join(r1, "round.json"), map[string]any{
		"schema": cleanReviewSchema, "round": "impl", "stage": "code",
		"base": base, "head": c1, "head_tree": t1, "packet_bytes": 120,
		"requested_reviewers": []string{"agy-claude"},
		"reviewers":           map[string]any{"agy-claude": map[string]any{"status": "completed", "observed_model": "claude-opus-5-5-high"}},
	})
	writeJSON(t, filepath.Join(r1, "findings.json"), []map[string]any{
		{"id": "agy-claude-F1", "reviewer": "agy-claude", "severity": "major", "link_kind": "rule", "introduced_by_change": "yes", "location": "a.go:2", "claim": "secret /Users/alice/claim.go"},
		{"id": "agy-claude-F2", "reviewer": "agy-claude", "severity": "minor", "link_kind": "none", "introduced_by_change": "no", "location": "/Users/alice/leak.go:10", "claim": "another /Volumes/dev/x"},
		{"id": "agy-claude-F3", "reviewer": "agy-claude", "severity": "low", "link_kind": "none", "introduced_by_change": "no", "location": "a.go\x00:2", "claim": "nul byte location"},
	})
	write(t, r1, "ledger.jsonl", strings.Join([]string{
		`{"action":"disposition","finding":"agy-claude-F1","disposition":"reject","evidence":"disproved in /Users/alice/ev.go"}`,
		`{"action":"disposition","finding":"agy-claude-F2","disposition":"defer","to":"#48"}`,
		`{"action":"disposition","finding":"agy-claude-F3","disposition":"reject","evidence":"nul scrubbed"}`,
	}, "\n")+"\n")

	rep, code, err := Import(ImportOptions{Dir: dir, Base: base, RoundDirs: []string{r1}})
	if code != verify.ExitPass || err != nil || rep.Stats == nil || rep.Stats.Disputed() != 3 || rep.Stats.Rejected != 2 || rep.Stats.Deferred != 1 {
		t.Fatalf("disputed import = (code %d, stats %+v, err %v)", code, rep.Stats, err)
	}
	b, err := os.ReadFile(rep.Path)
	must(t, err)
	sb := string(b)
	for _, want := range []string{
		"rounds 1 · fixed 0 · rejected 2 · deferred 1 · duplicate 0",
		"Disputed findings (3):",
		"- code/impl `agy-claude-F1` [major] reject (`a.go:2`)",
		"- code/impl `agy-claude-F2` [minor] defer -> `#48`\n",
		"- code/impl `agy-claude-F3` [low] reject\n",
	} {
		if !strings.Contains(sb, want) {
			t.Fatalf("report missing %q:\n%s", want, sb)
		}
	}
	for _, leaked := range []string{"/Users/alice", "/Volumes/dev", "leak.go", "ev.go", "claim.go", "\x00"} {
		if strings.Contains(sb, leaked) {
			t.Fatalf("report leaked %q:\n%s", leaked, sb)
		}
	}
	private, err := verify.PrivateDir(dir)
	must(t, err)
	st, stats := verify.ReviewDetails(private, t1, base)
	if st != "최신" || stats.Rounds != 1 || stats.Disputed() != 3 {
		t.Fatalf("ReviewDetails = (%q, %+v), want 최신 with 3 disputed", st, stats)
	}
	// Merging a subsequent standalone review on the same (HEAD, base) must preserve prior rounds stats.
	merged := mergeExistingReport(rep.Path, Report{Head: c1, Base: base, Outcomes: []Outcome{{Reviewer: "codex", Status: "ok", Output: "NO_FINDINGS"}}})
	if merged.Stats == nil || merged.Stats.Disputed() != 3 {
		t.Fatalf("mergeExistingReport dropped prior rounds stats: %+v", merged.Stats)
	}
}
