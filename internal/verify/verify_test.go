package verify

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jgoneit/assay-harness/internal/baseline"
)

// newRepo creates an isolated repository with a base commit on main (a.go, a_test.go, pkg/sub.txt)
// and a feat branch with one commit ahead of main.
func newRepo(t *testing.T) string {
	t.Helper()
	dir, home := t.TempDir(), t.TempDir()
	write(t, home, "gitconfig", "")
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "")
			os.Unsetenv(k)
		}
	}
	for k, v := range map[string]string{
		"HOME": home, "XDG_CONFIG_HOME": home, "ASSAY_HARNESS_DIR": "",
		"GIT_CONFIG_GLOBAL": filepath.Join(home, "gitconfig"), "GIT_CONFIG_NOSYSTEM": "1", "GIT_ATTR_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "T", "GIT_AUTHOR_EMAIL": "t@example.com", "GIT_AUTHOR_DATE": "2026-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME": "T", "GIT_COMMITTER_EMAIL": "t@example.com", "GIT_COMMITTER_DATE": "2026-01-01T00:00:00Z",
	} {
		t.Setenv(k, v)
	}
	git(t, dir, "init", "-q", "--template=", "-b", "main")
	write(t, dir, "a.go", "package a\n")
	write(t, dir, "a_test.go", "package a\n\n// one\n// two\n")
	write(t, dir, "pkg/sub.txt", "base\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "base")
	if who := git(t, dir, "log", "-1", "--format=%an <%ae>"); who != "T <t@example.com>" {
		t.Fatalf("commit author %q: machine Git identity leaked", who)
	}
	git(t, dir, "switch", "-qc", "feat")
	write(t, dir, "pkg/sub.txt", "feat\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "feat start")
	return dir
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func killedGit(t *testing.T, pattern string) {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	write(t, bin, "git", "#!/bin/sh\nfor a; do case \"$a\" in "+pattern+") kill -KILL $$;; esac; done\nexec '"+real+"' \"$@\"\n")
	if err := os.Chmod(filepath.Join(bin, "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRun(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(t *testing.T, dir string)
		command  []string
		wantCode int
		wantExit int
	}{
		{name: "pass", command: []string{"true"}, wantCode: ExitPass},
		{name: "fail", command: []string{"sh", "-c", "exit 3"}, wantCode: ExitFail, wantExit: 3},
		{name: "signal", command: []string{"sh", "-c", "kill -TERM $$"}, wantCode: ExitFail, wantExit: -1},
		{name: "dirty refused", setup: func(t *testing.T, d string) { write(t, d, "x.txt", "x") },
			command: []string{"touch", "ran"}, wantCode: ExitRefused},
		{name: "creates a file", command: []string{"touch", "new.txt"}, wantCode: ExitChanged},
		{name: "commits", command: []string{"git", "commit", "--allow-empty", "-qm", "x"}, wantCode: ExitChanged},
		{name: "fails and changes", command: []string{"sh", "-c", "touch y; exit 1"}, wantCode: ExitChanged, wantExit: 1},
		{name: "cannot start", command: []string{"no-such-command-for-assay-harness"}, wantCode: ExitUsage},
		{name: "no command", wantCode: ExitUsage},
		{name: "git cannot start", setup: func(t *testing.T, d string) { t.Setenv("PATH", t.TempDir()) },
			command: []string{"/usr/bin/true"}, wantCode: ExitChanged},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			r, code, err := Run(Options{Dir: dir, Command: tc.command, Stdout: io.Discard, Stderr: io.Discard})
			if code != tc.wantCode {
				t.Fatalf("code = %d (err %v), want %d", code, err, tc.wantCode)
			}
			if (err != nil) != (code != ExitPass && code != ExitFail) {
				t.Errorf("err = %v with code %d", err, code)
			}
			if code == ExitPass || code == ExitFail || code == ExitChanged {
				if r.ExitCode != tc.wantExit || r.Pass != (code == ExitPass) {
					t.Errorf("ExitCode %d Pass %v, want %d %v", r.ExitCode, r.Pass, tc.wantExit, code == ExitPass)
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "ran")); err == nil {
				t.Error("the command ran although the run was refused")
			}
		})
	}
}

func TestRunPreservesSubprojectCwd(t *testing.T) {
	dir := newRepo(t)
	sub := filepath.Join(dir, "pkg")
	r, code, err := Run(Options{Dir: sub, Command: []string{"sh", "-c", "test -f sub.txt"}, Stdout: io.Discard, Stderr: io.Discard})
	if code != ExitPass || err != nil || r.RelDir != "pkg" {
		t.Fatalf("subproject verify = (code %d, relDir %q, err %v), want pass in pkg", code, r.RelDir, err)
	}
}

func TestBase(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(t *testing.T, dir string) (want string)
		base     string
		wantCode int
	}{
		{name: "default is the merge base with main", setup: func(t *testing.T, d string) string { return git(t, d, "rev-parse", "main") }},
		{name: "base equals HEAD is refused", wantCode: ExitRefused, setup: func(t *testing.T, d string) string {
			git(t, d, "switch", "-q", "main")
			return ""
		}},
		{name: "master fallback works when main is absent", setup: func(t *testing.T, d string) string {
			git(t, d, "branch", "-qm", "main", "master")
			return git(t, d, "rev-parse", "master")
		}},
		{name: "explicit base ahead of HEAD is used as given", base: "main", setup: func(t *testing.T, d string) string {
			git(t, d, "switch", "-q", "main")
			write(t, d, "later_test.go", "package a\n")
			git(t, d, "add", ".")
			git(t, d, "commit", "-qm", "main moves on")
			git(t, d, "switch", "-q", "feat")
			return git(t, d, "rev-parse", "main")
		}},
		{name: "origin/HEAD without shared history falls back to main", setup: func(t *testing.T, d string) string {
			want := git(t, d, "rev-parse", "main")
			git(t, d, "switch", "-q", "--orphan", "other")
			git(t, d, "commit", "-q", "--allow-empty", "-m", "unrelated")
			git(t, d, "update-ref", "refs/remotes/origin/other", "HEAD")
			git(t, d, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/other")
			git(t, d, "switch", "-q", "feat")
			return want
		}},
		{name: "origin/HEAD wins over main", setup: func(t *testing.T, d string) string {
			fork := git(t, d, "rev-parse", "HEAD")
			git(t, d, "commit", "--allow-empty", "-qm", "later")
			git(t, d, "update-ref", "refs/remotes/origin/main", fork)
			git(t, d, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
			return fork
		}},
		{name: "git killed reading origin/HEAD does not fall back to main", wantCode: ExitChanged, setup: func(t *testing.T, d string) string {
			git(t, d, "update-ref", "refs/remotes/origin/main", "HEAD")
			git(t, d, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
			killedGit(t, "*origin/HEAD*")
			return ""
		}},
		{name: "git killed in merge-base is not unrelated history", wantCode: ExitChanged,
			setup: func(t *testing.T, d string) string { killedGit(t, "merge-base"); return "" }},
		{name: "unknown base", base: "nope", wantCode: ExitRefused},
		{name: "no default base", wantCode: ExitRefused, setup: func(t *testing.T, d string) string {
			git(t, d, "branch", "-qm", "main", "trunk")
			return ""
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			want := ""
			if tc.setup != nil {
				want = tc.setup(t, dir)
			}
			r, code, err := Run(Options{Dir: dir, Base: tc.base, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard})
			if code != tc.wantCode {
				t.Fatalf("code = %d (err %v), want %d", code, err, tc.wantCode)
			}
			if code == ExitPass && r.Base != want {
				t.Errorf("Base = %s, want %s", r.Base, want)
			}
		})
	}
	newRepo(t)
	if _, code, _ := Run(Options{Dir: t.TempDir(), Command: []string{"true"}}); code != ExitRefused {
		t.Errorf("outside a repository: code = %d, want %d", code, ExitRefused)
	}
}

func TestBaselineAndDeltaVerify(t *testing.T) {
	dir := newRepo(t)
	// Script fails with TestLegacy on base, and adds TestNewFail if a.go contains "BREAK".
	script := "#!/bin/sh\necho '--- FAIL: TestLegacy (0.01s)'\nif grep -q BREAK a.go; then echo '--- FAIL: TestNewFail (0.01s)'; fi\nexit 1\n"
	git(t, dir, "switch", "-q", "main")
	write(t, dir, "check.sh", script)
	if err := os.Chmod(filepath.Join(dir, "check.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "check.sh")
	git(t, dir, "commit", "-qm", "add check")

	// Capture failing baseline in-place on main (exits 1, still saves record).
	rec, path, code, err := CaptureBaseline(BaselineOptions{Dir: dir, Command: []string{"./check.sh"}, Stdout: io.Discard, Stderr: io.Discard})
	if code != ExitFail || err != nil || path == "" || !slices.Equal(rec.Failures, []string{"TestLegacy"}) {
		t.Fatalf("CaptureBaseline = (code %d, path %q, rec %+v, err %v)", code, path, rec, err)
	}

	git(t, dir, "switch", "-qc", "work")
	write(t, dir, "a.go", "package a\n// safe change\n")
	git(t, dir, "add", "a.go")
	git(t, dir, "commit", "-qm", "safe")
	r, code, err := Run(Options{Dir: dir, Command: []string{"./check.sh"}, Stdout: io.Discard, Stderr: io.Discard})
	if code != ExitFail || err != nil || r.Baseline.Status != "unchanged_fail" || !slices.Equal(r.Baseline.Kept, []string{"TestLegacy"}) {
		t.Fatalf("unchanged_fail verify = (code %d, baseline %+v, err %v)", code, r.Baseline, err)
	}

	write(t, dir, "a.go", "package a\n// BREAK\n")
	git(t, dir, "add", "a.go")
	git(t, dir, "commit", "-qm", "regress")
	r, code, err = Run(Options{Dir: dir, Command: []string{"./check.sh"}, Stdout: io.Discard, Stderr: io.Discard})
	if code != ExitFail || err != nil || r.Baseline.Status != "regressed" || !slices.Equal(r.Baseline.New, []string{"TestNewFail"}) {
		t.Fatalf("regressed verify = (code %d, baseline %+v, err %v)", code, r.Baseline, err)
	}

	// Capture baseline via --worktree from the feature branch for a passing command.
	rec2, _, code2, err2 := CaptureBaseline(BaselineOptions{Dir: dir, Worktree: true, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard})
	if code2 != ExitPass || err2 != nil || !rec2.Pass {
		t.Fatalf("CaptureBaseline --worktree = (code %d, rec %+v, err %v)", code2, rec2, err2)
	}
	r2, code2, _ := Run(Options{Dir: dir, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard})
	if code2 != ExitPass || r2.Baseline.Status != "parity_pass" {
		t.Fatalf("parity_pass = (code %d, baseline %+v)", code2, r2.Baseline)
	}

	// Corrupted baseline record must fail loudly with ExitUsage instead of silently falling back to "none".
	private, err := PrivateDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	corruptPath := baseline.Path(private, rec2.Base, ".", []string{"true"})
	if err := os.WriteFile(corruptPath, []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, code3, err3 := Run(Options{Dir: dir, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard}); code3 != ExitUsage || err3 == nil {
		t.Fatalf("corrupt baseline Run = (code %d, err %v), want ExitUsage", code3, err3)
	}
}

func TestRefreshBrief(t *testing.T) {
	dir := newRepo(t)
	// Before verify runs, RefreshBrief initializes brief.md with 미실행 and exits 1.
	r, _, code, err := RefreshBrief(dir, "", "ko")
	if code != ExitFail || err != nil || !r.Unverified {
		t.Fatalf("unverified RefreshBrief = (code %d, unverified %v, err %v)", code, r.Unverified, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ".git", "assay-harness", "brief.md")); !strings.Contains(string(b), "검증 **미실행**") {
		t.Fatalf("unverified brief missing marker:\n%s", b)
	}

	// Run verify once, then edit brief prose and refresh without rerunning command.
	if _, code, err := Run(Options{Dir: dir, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard}); code != ExitPass || err != nil {
		t.Fatalf("Run = (%d, %v)", code, err)
	}
	write(t, dir, ".git/assay-harness/brief.md", openMark+"\nstale\n"+closeMark+"\nSee `pkg/sub.txt:1`.\n")
	r, refs, code, err := RefreshBrief(dir, "", "ko")
	if code != ExitPass || err != nil || r.Unverified || refs.OK != 1 || len(refs.Unmentioned) != 0 {
		t.Fatalf("verified RefreshBrief = (code %d, unverified %v, refs %+v, err %v)", code, r.Unverified, refs, err)
	}
}

func TestTally(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "old_test.go", "old-1\nold-2\nold-3\n")
	write(t, dir, "keep_test.go", "keep-1\nkeep-2\n")
	write(t, dir, "move_test.go", "move-1\nmove-2\nmove-3\n")
	write(t, dir, "helper.go", "help-1\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "more tests")
	git(t, dir, "branch", "-qf", "main")
	write(t, dir, "a.go", "package a\n\nvar X = 1\n")
	write(t, dir, "b_test.go", "new-1\nnew-2\n")
	write(t, dir, "a_test.go", "package a\n\n// one\n")
	git(t, dir, "rm", "-q", "old_test.go")
	git(t, dir, "mv", "keep_test.go", "keep.txt")
	git(t, dir, "mv", "helper.go", "helper_test.go")
	git(t, dir, "mv", "move_test.go", "moved_test.go")
	write(t, dir, "moved_test.go", "move-1\nmove-2\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "change")

	r, code, err := Run(Options{Dir: dir, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard})
	if code != ExitPass {
		t.Fatalf("code = %d, err %v", code, err)
	}
	checks := []struct {
		name      string
		got, want Counts
	}{
		{"Other", r.Other, Counts{Paths: []string{"a.go", "helper.go", "keep.txt"}, Added: 4, Deleted: 1}},
		{"NewTests", r.NewTests, Counts{Paths: []string{"b_test.go", "helper_test.go"}, Added: 3}},
		{"ChangedTests", r.ChangedTests, Counts{Paths: []string{"a_test.go", "move_test.go"}, Shrunk: []string{"a_test.go", "move_test.go"}, Deleted: 2}},
		{"DeletedTests", r.DeletedTests, Counts{Paths: []string{"keep_test.go", "old_test.go"}, Deleted: 5}},
	}
	for _, c := range checks {
		slices.Sort(c.got.Paths)
		if !slices.Equal(c.got.Paths, c.want.Paths) || !slices.Equal(c.got.Shrunk, c.want.Shrunk) || c.got.Added != c.want.Added || c.got.Deleted != c.want.Deleted {
			t.Errorf("%s = %v %v %v, want %v %v %v", c.name, c.got, c.got.Paths, c.got.Shrunk, c.want, c.want.Paths, c.want.Shrunk)
		}
	}
}

func TestIsTest(t *testing.T) {
	for path, want := range map[string]bool{
		"a_test.go": true, "pkg/a_test.go": true, "test_a.py": true, "a_test.py": true,
		"web/a.test.ts": true, "web/a.spec.jsx": true, "test/x.sh": true, "src/test/java/A.java": true,
		"OrderMapperTest.java": true, "OrderMapperIT.java": true,
		"pkg/testdata/in.txt": true, "web/__tests__/a.js": true, "spec/a_spec.rb": true,
		"a.go": false, "test.go": false, "contest.py": false, "testing/a.go": false, "lib.rs": false,
		"latest.txt": false, "pkg/test": false, "fixtures/a.json": false,
	} {
		if got := IsTest(path); got != want {
			t.Errorf("IsTest(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestPrivateDir(t *testing.T) {
	dir := newRepo(t)
	wt := filepath.Join(t.TempDir(), "wt")
	git(t, dir, "worktree", "add", "-q", wt, "main")
	mainDir, err1 := PrivateDir(dir)
	linked, err2 := PrivateDir(wt)
	if err := errors.Join(err1, err2); err != nil || mainDir != filepath.Join(dir, ".git", "assay-harness") || !filepath.IsAbs(linked) || linked == mainDir {
		t.Fatalf("PrivateDir = %q and %q (%v)", mainDir, linked, err)
	}
	override := t.TempDir()
	t.Setenv("ASSAY_HARNESS_DIR", override)
	oMain, err3 := PrivateDir(dir)
	oLinked, err4 := PrivateDir(wt)
	if err := errors.Join(err3, err4); err != nil || !strings.HasPrefix(oMain, override) || oMain == oLinked {
		t.Fatalf("ASSAY_HARNESS_DIR = %q and %q (%v)", oMain, oLinked, err)
	}
	t.Setenv("ASSAY_HARNESS_DIR", "relative/dir")
	if _, err := PrivateDir(dir); !errors.Is(err, ErrPrivateDirUsage) {
		t.Fatalf("relative ASSAY_HARNESS_DIR err = %v, want ErrPrivateDirUsage", err)
	}
}

func TestReviewState(t *testing.T) {
	private, tree := filepath.Join(t.TempDir(), "repo[1]"), strings.Repeat("c", 40)
	dir := filepath.Join(private, "reviews")
	report := func(name, base, table, body string) {
		head := "HEAD `h`\nbase `" + base + "`\npacket 1 bytes\n\n| reviewer | status |\n| --- | --- |\n"
		if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, name), []byte(head+table+"\n## claude\n\n"+body), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	steps := []func(){
		func() { report("x.md.1.tmp", "b", "", ""); report(".DS_Store", "b", "", "") },
		func() { report("dddddddddddd.md", "b", "| codex | ok |\n", "x\n") },
		func() { report("cccccccccccc.md", "b", "| claude | unavailable: x |\n", "| claude | ok |\nbase `b`\n") },
		func() { report("cccccccccccc.md", "a", "| codex | ok |\n", "x\n") },
		func() { report("cccccccccccc.md", "b", "| claude | unavailable: x |\n| codex | ok |\n", "x\n") },
	}
	for i, want := range []string{"없음", "낡음", "낡음", "낡음", "최신"} {
		if steps[i](); ReviewState(private, tree, "b") != want {
			t.Fatalf("step %d: ReviewState = %q, want %q", i, ReviewState(private, tree, "b"), want)
		}
	}
}

func TestRunReadsReviewAfterCommand(t *testing.T) {
	dir := newRepo(t)
	report := filepath.Join(".git", "assay-harness", "reviews", git(t, dir, "rev-parse", "HEAD^{tree}")[:12]+".md")
	head := "HEAD `h`\\nbase `" + git(t, dir, "rev-parse", "main") + "`\\n\\n"
	cmd := "mkdir -p " + filepath.Dir(report) + " && printf '" + head + "| claude | ok |\\n' > " + report
	if r, code, err := Run(Options{Dir: dir, Command: []string{"sh", "-c", cmd}}); err != nil || code != ExitPass || r.Review != "최신" {
		t.Fatalf("Run = %q, %d, %v; want 최신", r.Review, code, err)
	}
}

func TestFactsKoAndEn(t *testing.T) {
	r := Result{
		Head: strings.Repeat("a", 40), Base: strings.Repeat("b", 40), RelDir: ".", Pass: true, Duration: 1840 * time.Millisecond,
		Command: []string{"go", "test", "./..."}, Baseline: baseline.Delta{Status: "parity_pass"},
		Other:        Counts{Paths: []string{"a.go", "b.go"}, Added: 85, Deleted: 12},
		ChangedTests: Counts{Paths: []string{"order_test.go", "pay_test.go"}, Shrunk: []string{"order_test.go"}, Added: 2, Deleted: 7},
		Review:       "최신",
	}
	refs := Refs{Total: 6, OK: 5, Unmentioned: []string{"b.go"}}
	gotKo := FactsLang(r, refs, "ko")
	if !strings.Contains(gotKo, "검증 **통과** (`go test ./...`, 1.8초) · 기준선 동치 통과 ·") || !strings.Contains(gotKo, "리뷰 최신") {
		t.Errorf("FactsLang(ko) =\n%s", gotKo)
	}
	gotEn := FactsLang(r, refs, "en")
	if !strings.Contains(gotEn, "**Verified** `aaaaaaa` (base `bbbbbbb`) · check **PASS** (`go test ./...`, 1.8s) · baseline parity pass") || !strings.Contains(gotEn, "review fresh") {
		t.Errorf("FactsLang(en) =\n%s", gotEn)
	}
	if strings.Contains(gotKo, "보류·기각") || strings.Contains(gotEn, "disputed") {
		t.Errorf("zero-disputed facts unexpectedly mentioned disputed:\n%s\n%s", gotKo, gotEn)
	}
	r.ReviewStats = ReviewStats{Rounds: 2, Fixed: 3, Rejected: 1, Deferred: 1}
	if got := FactsLang(r, refs, "ko"); !strings.Contains(got, "리뷰 최신 (보류·기각 2건)") {
		t.Errorf("disputed FactsLang(ko) =\n%s", got)
	}
	if got := FactsLang(r, refs, "en"); !strings.Contains(got, "review fresh (2 disputed)") {
		t.Errorf("disputed FactsLang(en) =\n%s", got)
	}
}

func TestBriefAndFenceSafety(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "a.go", "package a\n\nvar X = 1\n")
	write(t, dir, "b.go", "package a\n")
	write(t, dir, "c.go", "x\ny")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "change")
	r, code, err := Run(Options{Dir: dir, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard})
	if code != ExitPass {
		t.Fatalf("code = %d, err %v", code, err)
	}
	path := filepath.Join(dir, ".git", "assay-harness", "brief.md")
	// Odd backtick inside a fenced code block must not invert parity for subsequent citations.
	tail := "\n```sh\nerror: cannot open `foo'\n```\nSee `a.go:3`, `a.go#L2-L3`, `c.go:2`, `pkg/sub.txt:1`, `a.go:4`, `a.go:3-2`, `gone.go:1`, `a.go:0`.\n"
	write(t, dir, ".git/assay-harness/brief.md", openMark+"\nstale\n"+closeMark+tail)
	refs, err := Brief(path, r)
	if err != nil || refs.Total != 8 || refs.OK != 4 || !slices.Equal(refs.Unmentioned, []string{"b.go"}) || refs.Digest == "" {
		t.Fatalf("refs = %+v (err %v), want Total=8 OK=4 Unmentioned=[b.go]", refs, err)
	}
	write(t, dir, ".git/assay-harness/brief.md", "no block\n")
	if _, err := Brief(path, r); err == nil {
		t.Error("expected error when facts block is missing")
	}
}
