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
)

// newRepo makes a repository isolated from the machine's Git configuration, with one commit on
// main (a.go, a_test.go) and a branch feat checked out on top of it.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	empty := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(empty, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, kv := range os.Environ() { // a Git hook exports GIT_INDEX_FILE, GIT_CONFIG_PARAMETERS, ...
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "")
			os.Unsetenv(k)
		}
	}
	for k, v := range map[string]string{ // no user, global or system Git files reach the repository
		"HOME": filepath.Dir(empty), "XDG_CONFIG_HOME": filepath.Dir(empty),
		"GIT_CONFIG_GLOBAL": empty, "GIT_CONFIG_NOSYSTEM": "1", "GIT_ATTR_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "T", "GIT_AUTHOR_EMAIL": "t@example.com", "GIT_AUTHOR_DATE": "2026-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME": "T", "GIT_COMMITTER_EMAIL": "t@example.com", "GIT_COMMITTER_DATE": "2026-01-01T00:00:00Z",
	} {
		t.Setenv(k, v)
	}
	git(t, dir, "init", "-q", "--template=", "-b", "main") // no hooks or excludes from the machine
	write(t, dir, "a.go", "package a\n")
	write(t, dir, "a_test.go", "package a\n\n// one\n// two\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "base")
	if who := git(t, dir, "log", "-1", "--format=%an <%ae>"); who != "T <t@example.com>" {
		t.Fatalf("commit author %q: the machine's Git identity leaked into the test", who)
	}
	git(t, dir, "switch", "-qc", "feat")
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

// killedGit puts a git first on PATH that kills itself when an argument matches pattern (an sh
// case pattern) and otherwise runs the real git.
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
		{name: "private folder is not dirt", setup: func(t *testing.T, d string) { write(t, d, ".git/assay-harness/brief.md", "b") },
			command: []string{"true"}, wantCode: ExitPass},
		{name: "creates a file", command: []string{"touch", "new.txt"}, wantCode: ExitChanged},
		{name: "edits a tracked file", command: []string{"sh", "-c", "echo x >> a.go"}, wantCode: ExitChanged},
		{name: "commits", command: []string{"git", "commit", "--allow-empty", "-qm", "x"}, wantCode: ExitChanged},
		{name: "fails and changes", command: []string{"sh", "-c", "touch y; exit 1"}, wantCode: ExitChanged, wantExit: 1},
		{name: "writes the private folder", command: []string{"sh", "-c", "mkdir -p .git/assay-harness && touch .git/assay-harness/x"}, wantCode: ExitPass},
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

func TestBase(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(t *testing.T, dir string) (want string)
		base     string
		wantCode int
	}{
		{name: "default is the merge base with main", setup: func(t *testing.T, d string) string { return git(t, d, "rev-parse", "main") }},
		{name: "explicit base", base: "main", setup: func(t *testing.T, d string) string { return git(t, d, "rev-parse", "main") }},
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
			git(t, d, "commit", "--allow-empty", "-qm", "on feat")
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
	newRepo(t) // clears inherited GIT_* such as GIT_DIR for the rest of the test
	if _, code, _ := Run(Options{Dir: t.TempDir(), Command: []string{"true"}}); code != ExitRefused {
		t.Errorf("outside a repository: code = %d, want %d", code, ExitRefused)
	}
}

func TestTally(t *testing.T) {
	dir := newRepo(t)
	// Contents share no lines, so git pairs only the explicit git mv commands as renames.
	write(t, dir, "old_test.go", "old-1\nold-2\nold-3\n")
	write(t, dir, "keep_test.go", "keep-1\nkeep-2\n")
	write(t, dir, "move_test.go", "move-1\n")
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
		// keep.txt +2 and helper.go -1: a rename across the test boundary counts in full.
		{"Other", r.Other, Counts{Paths: []string{"a.go", "helper.go", "keep.txt"}, Added: 4, Deleted: 1}},
		{"NewTests", r.NewTests, Counts{Paths: []string{"b_test.go", "helper_test.go"}, Added: 3}},
		// A test renamed within the tests is named as it was at base.
		{"ChangedTests", r.ChangedTests, Counts{Paths: []string{"a_test.go", "move_test.go"}, Deleted: 1}},
		{"DeletedTests", r.DeletedTests, Counts{Paths: []string{"keep_test.go", "old_test.go"}, Deleted: 5}},
	}
	for _, c := range checks {
		slices.Sort(c.got.Paths)
		if !slices.Equal(c.got.Paths, c.want.Paths) || c.got.Added != c.want.Added || c.got.Deleted != c.want.Deleted {
			t.Errorf("%s = %+v, want %+v", c.name, c.got, c.want)
		}
	}
}

func TestIsTest(t *testing.T) {
	for path, want := range map[string]bool{
		"a_test.go": true, "pkg/a_test.go": true, "test_a.py": true, "a_test.py": true,
		"web/a.test.ts": true, "web/a.spec.jsx": true, "test/x.sh": true, "src/test/java/A.java": true,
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
	main, err1 := PrivateDir(dir)
	linked, err2 := PrivateDir(wt)
	if err := errors.Join(err1, err2); err != nil || main != filepath.Join(dir, ".git", "assay-harness") || !filepath.IsAbs(linked) || linked == main {
		t.Fatalf("PrivateDir = %q and %q (%v): want the main .git/assay-harness and another absolute folder for the worktree", main, linked, err)
	}
}

func TestReviewState(t *testing.T) {
	private, tree := filepath.Join(t.TempDir(), "repo[1]"), strings.Repeat("c", 40) // [1] is not a pattern
	dir := filepath.Join(private, "reviews")
	report := func(name, base, table, body string) {
		head := "HEAD `h`\nbase `" + base + "`\npacket 1 bytes\n\n| reviewer | status |\n| --- | --- |\n"
		if err := errors.Join(os.MkdirAll(dir, 0o755), os.WriteFile(filepath.Join(dir, name), []byte(head+table+"\n## claude\n\n"+body), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	steps := []func(){func() { report("x.md.1.tmp", "b", "", ""); report(".DS_Store", "b", "", "") }, // not reports
		func() { report("dddddddddddd.md", "b", "| codex | ok |\n", "x\n") },
		func() { report("cccccccccccc.md", "b", "| claude | unavailable: x |\n", "| claude | ok |\nbase `b`\n") },
		func() { report("cccccccccccc.md", "a", "| codex | ok |\n", "x\n") }, // reviewed a narrower range than verify checks
		func() { report("cccccccccccc.md", "b", "| claude | unavailable: x |\n| codex | ok |\n", "x\n") }}
	for i, want := range []string{"없음", "낡음", "낡음", "낡음", "최신"} { // a reviewer's answer cannot claim a status
		if steps[i](); ReviewState(private, tree, "b") != want {
			t.Fatalf("step %d: ReviewState = %q, want %q", i, ReviewState(private, tree, "b"), want)
		}
	}
}

func TestRunReadsReviewAfterCommand(t *testing.T) {
	dir := newRepo(t)
	report := filepath.Join(".git", "assay-harness", "reviews", git(t, dir, "rev-parse", "HEAD^{tree}")[:12]+".md")
	head := "HEAD `h`\\nbase `" + git(t, dir, "rev-parse", "main") + "`\\n\\n" // verify's default base
	cmd := "mkdir -p " + filepath.Dir(report) + " && printf '" + head + "| claude | ok |\\n' > " + report
	if r, code, err := Run(Options{Dir: dir, Command: []string{"sh", "-c", cmd}}); err != nil || code != ExitPass || r.Review != "최신" {
		t.Fatalf("Run = %q, %d, %v; want 최신 from the report the command wrote", r.Review, code, err)
	}
}

func TestFacts(t *testing.T) {
	r := Result{Head: strings.Repeat("a", 40), Base: strings.Repeat("b", 40), Pass: true, Duration: 1840 * time.Millisecond,
		Command: []string{"go", "test", "./..."}, Other: Counts{Paths: []string{"a.go", "b.go"}, Added: 85, Deleted: 12},
		ChangedTests: Counts{Paths: []string{"order_test.go"}, Added: 2, Deleted: 7}, Review: "없음"}
	refs := Refs{Total: 6, OK: 5, Unmentioned: []string{"b.go"}}
	want := "<!-- assay-harness:facts -->\n" +
		"**자동 확인** `aaaaaaa` (변경 전 `bbbbbbb`) · 검증 **통과** 1.8초 · 테스트 외 2파일 +85/-12 · " +
		"테스트 추가 0 · 수정 1 · 삭제 0 · 가리킨 줄 5/6 있음 · 브리프에 없는 변경 파일 1 (`b.go`) · 리뷰 없음\n" +
		"<details><summary>검증 명령과 테스트 파일</summary>\n\n" +
		"`go test ./...` · 테스트 추가 0 +0/-0 · 수정 1 +2/-7 (`order_test.go`) · 삭제 0 +0/-0\n" +
		"</details>\n" +
		"<!-- /assay-harness:facts -->"
	if got := Facts(r, refs); got != want {
		t.Errorf("Facts =\n%s\nwant\n%s", got, want)
	}
	r.Pass = false
	r.DeletedTests = Counts{Paths: []string{"old_test.go"}, Deleted: 9}
	if got := Facts(r, Refs{}); !strings.Contains(got, "(변경 전 `bbbbbbb`) · 검증 **실패** ") ||
		!strings.Contains(got, "· 삭제 1 (`old_test.go`) · 가리킨 줄 0/0 있음 · 브리프에 없는 변경 파일 0 · 리뷰 없음\n") ||
		!strings.Contains(got, "· 삭제 1 +0/-9\n") {
		t.Errorf("Facts =\n%s", got)
	}
}

func TestBrief(t *testing.T) {
	dir := newRepo(t)
	write(t, dir, "a.go", "package a\n\nvar X = 1\n") // three lines
	write(t, dir, "b.go", "package a\n")
	write(t, dir, "c.go", "x\ny") // two lines, the last without a newline
	write(t, dir, "d d.go", "x\n")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "change")
	r, code, err := Run(Options{Dir: dir, Command: []string{"true"}, Stdout: io.Discard, Stderr: io.Discard})
	if code != ExitPass {
		t.Fatalf("code = %d, err %v", code, err)
	}
	path := filepath.Join(dir, ".git", "assay-harness", "brief.md")
	read := func() string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}

	refs, err := Brief(path, r) // a missing brief starts from the template
	if want := Facts(r, refs) + strings.TrimPrefix(briefTemplate, openMark+"\n"+closeMark); err != nil || read() != want {
		t.Fatalf("new brief (err %v) =\n%s\nwant\n%s", err, read(), want)
	}

	head := "intro\n"
	tail := "\nSee `a.go:3`, `a.go:2-3`, `c.go:2`, `d d.go:1`, `ratio 3:2`, `a.go:4`, `a.go:3-2`, `gone.go:1`, `a.go:0`.\n"
	write(t, dir, ".git/assay-harness/brief.md", head+openMark+"\nstale\n"+closeMark+tail)
	refs, err = Brief(path, r)
	if want := (Refs{Total: 7, OK: 3, Unmentioned: []string{"b.go"}}); err != nil || refs.Total != want.Total ||
		refs.OK != want.OK || !slices.Equal(refs.Unmentioned, want.Unmentioned) {
		t.Errorf("refs = %+v (err %v), want %+v", refs, err, want)
	}
	first := read()
	if want := head + Facts(r, refs) + tail; first != want {
		t.Errorf("brief =\n%s\nwant\n%s", first, want)
	}
	if _, err := Brief(path, r); err != nil || read() != first {
		t.Errorf("a second run changed the brief (err %v)", err)
	}

	// A path is named only in backticks, alone or before a colon: never as part of a longer path,
	// and never in plain text.
	mentions := checkRefs(Result{Other: Counts{Paths: []string{"main.go", "cmd/tool/main.go", "fee.go", "x.go", "d d.go", "web/+page.svelte"}}},
		"See `cmd/tool/main.go`, `old+main.go`, fee.go, `x.go.bak`, `d d.go` and `web/+page.svelte:3`."+
			" Not inside a pair: `label`x.go: and `y`fee.go`z`, then an unclosed `main.go:1")
	if want := []string{"main.go", "fee.go", "x.go"}; !slices.Equal(mentions.Unmentioned, want) {
		t.Errorf("Unmentioned = %q, want %q", mentions.Unmentioned, want)
	}
	if refs := checkRefs(r, "See `label`a.go:3` here."); refs.Total != 0 { // a.go:3 is outside any pair
		t.Errorf("a reference outside a paired code span was counted: %+v", refs)
	}

	// A command or a path holding a newline or the closing marker cannot end the block early.
	odd := r
	odd.Command = []string{"echo", "x\n" + closeMark + " " + closeMark, "<!--\n/assay-harness:facts -->"}
	odd.DeletedTests = Counts{Paths: []string{"y\n" + closeMark + "_test.go"}}
	if _, err := Brief(path, odd); err != nil {
		t.Fatal(err)
	}
	once := read()
	if _, err := Brief(path, odd); err != nil || read() != once || strings.Count(once, openMark) != 1 {
		t.Errorf("a marker in the command broke the block (err %v):\n%s", err, read())
	}

	// The block is opened by the first opening marker and closed by the first closing marker after
	// it, on one line or several; a marker further down, as in a quoted example, is text.
	quoted := " tail\n```\n" + closeMark + "\n```\n"
	write(t, dir, ".git/assay-harness/brief.md", "intro "+openMark+" old "+closeMark+quoted)
	refs, err = Brief(path, r)
	if want := "intro " + Facts(r, refs) + quoted; err != nil || read() != want {
		t.Errorf("one-line block (err %v) =\n%s\nwant\n%s", err, read(), want)
	}

	write(t, dir, ".git/assay-harness/brief.md", "no block\n")
	if _, err := Brief(path, r); err == nil || read() != "no block\n" {
		t.Errorf("a brief without a facts block: err %v, brief %q", err, read())
	}
}
