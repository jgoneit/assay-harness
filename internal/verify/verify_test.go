package verify

import (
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
	git(t, dir, "init", "-q", "-b", "main")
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
		name       string
		setup      func(t *testing.T, dir string)
		command    []string
		allowDirty bool
		wantCode   int
		wantExit   int
		wantDirty  bool
	}{
		{name: "pass", command: []string{"true"}, wantCode: ExitPass},
		{name: "fail", command: []string{"sh", "-c", "exit 3"}, wantCode: ExitFail, wantExit: 3},
		{name: "signal", command: []string{"sh", "-c", "kill -TERM $$"}, wantCode: ExitFail, wantExit: -1},
		{name: "dirty refused", setup: func(t *testing.T, d string) { write(t, d, "x.txt", "x") },
			command: []string{"touch", "ran"}, wantCode: ExitRefused, wantDirty: true},
		{name: "dirty allowed", setup: func(t *testing.T, d string) { write(t, d, "x.txt", "x") },
			command: []string{"true"}, allowDirty: true, wantCode: ExitPass, wantDirty: true},
		{name: "private folder is not dirt", setup: func(t *testing.T, d string) { write(t, d, ".assay-harness/brief.md", "b") },
			command: []string{"true"}, wantCode: ExitPass},
		{name: "creates a file", command: []string{"touch", "new.txt"}, wantCode: ExitChanged},
		{name: "edits a tracked file", command: []string{"sh", "-c", "echo x >> a.go"}, wantCode: ExitChanged},
		{name: "commits", command: []string{"git", "commit", "--allow-empty", "-qm", "x"}, wantCode: ExitChanged},
		{name: "fails and changes", command: []string{"sh", "-c", "touch y; exit 1"}, wantCode: ExitChanged, wantExit: 1},
		{name: "writes the private folder", command: []string{"sh", "-c", "mkdir -p .assay-harness && touch .assay-harness/x"}, wantCode: ExitPass},
		{name: "cannot start", command: []string{"no-such-command-for-assay-harness"}, wantCode: ExitUsage},
		{name: "no command", wantCode: ExitUsage},
		{name: "command from config", setup: commitConfig(`{"verify": ["sh", "-c", "exit 5"]}`), wantCode: ExitFail, wantExit: 5},
		{name: "argv wins over config", setup: commitConfig(`{"verify": ["false"]}`), command: []string{"true"}, wantCode: ExitPass},
		{name: "unknown config key", setup: commitConfig(`{"verfy": ["true"]}`), command: []string{"true"}, wantCode: ExitUsage},
		{name: "broken config", setup: commitConfig(`{"verify": `), command: []string{"true"}, wantCode: ExitUsage},
		{name: "config with a second object", setup: commitConfig(`{"verify": ["true"]} {"verfy": 1}`), wantCode: ExitUsage},
		{name: "config with a trailing brace", setup: commitConfig(`{"verify": ["true"]}}`), wantCode: ExitUsage},
		{name: "git cannot start", setup: func(t *testing.T, d string) { t.Setenv("PATH", t.TempDir()) },
			command: []string{"/usr/bin/true"}, wantCode: ExitChanged},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			r, code, err := Run(Options{Dir: dir, AllowDirty: tc.allowDirty, Command: tc.command, Stdout: io.Discard, Stderr: io.Discard})
			if code != tc.wantCode {
				t.Fatalf("code = %d (err %v), want %d", code, err, tc.wantCode)
			}
			if (err != nil) != (code != ExitPass && code != ExitFail) {
				t.Errorf("err = %v with code %d", err, code)
			}
			if code == ExitPass || code == ExitFail || code == ExitChanged {
				if r.ExitCode != tc.wantExit || r.Pass != (code == ExitPass) || r.Dirty != tc.wantDirty {
					t.Errorf("ExitCode %d Pass %v Dirty %v, want %d %v %v", r.ExitCode, r.Pass, r.Dirty, tc.wantExit, code == ExitPass, tc.wantDirty)
				}
			}
			if _, err := os.Stat(filepath.Join(dir, "ran")); err == nil {
				t.Error("the command ran although the run was refused")
			}
		})
	}
}

// commitConfig commits .assay-harness.json with the given content.
func commitConfig(content string) func(t *testing.T, dir string) {
	return func(t *testing.T, dir string) {
		write(t, dir, ".assay-harness.json", content)
		git(t, dir, "add", ".")
		git(t, dir, "commit", "-qm", "config")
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
	if _, code, _ := Run(Options{Dir: t.TempDir(), Command: []string{"true"}}); code != ExitRefused {
		t.Errorf("outside a repository: code = %d, want %d", code, ExitRefused)
	}
}

func TestTally(t *testing.T) {
	dir := newRepo(t)
	// Contents share no lines, so git pairs only the explicit git mv as a rename.
	write(t, dir, "old_test.go", "old-1\nold-2\nold-3\n")
	write(t, dir, "keep_test.go", "keep-1\nkeep-2\n")
	write(t, dir, "helper.go", "help-1\n")
	write(t, dir, "fixtures/case.json", "{}\n")
	write(t, dir, ".assay-harness.json", `{"test_paths": ["fixtures/"], "retired": 1}}`)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "more tests")
	git(t, dir, "branch", "-qf", "main")
	write(t, dir, "a.go", "package a\n\nvar X = 1\n")
	write(t, dir, "b_test.go", "new-1\nnew-2\n")
	write(t, dir, "a_test.go", "package a\n\n// one\n")
	git(t, dir, "rm", "-q", "old_test.go", "fixtures/case.json")
	git(t, dir, "mv", "keep_test.go", "keep.txt")
	git(t, dir, "mv", "helper.go", "helper_test.go")
	write(t, dir, ".assay-harness.json", `{"test_paths": ["newfix/"]}`) // drops fixtures/, adds newfix/
	write(t, dir, "newfix/a.json", "n\n")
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
		// a.go +2, .assay-harness.json +1/-1, newfix/a.json +1 (test_paths come from base),
		// keep.txt +2 and helper.go -1 (renames across the test boundary count in full)
		{"Other", r.Other, Counts{Files: 5, Added: 6, Deleted: 2}},
		{"NewTests", r.NewTests, Counts{Files: 2, Added: 3}},
		{"ChangedTests", r.ChangedTests, Counts{Files: 1, Deleted: 1}},
		{"DeletedTests", r.DeletedTests, Counts{Files: 3, Deleted: 6}},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %+v, want %+v", c.name, c.got, c.want)
		}
	}
	slices.Sort(r.TestFiles)
	if want := []string{"a_test.go", "fixtures/case.json", "keep_test.go", "old_test.go"}; !slices.Equal(r.TestFiles, want) {
		t.Errorf("TestFiles = %v, want %v", r.TestFiles, want)
	}
}

func TestIsTest(t *testing.T) {
	for path, want := range map[string]bool{
		"a_test.go": true, "pkg/a_test.go": true, "test_a.py": true, "a_test.py": true,
		"web/a.test.ts": true, "web/a.spec.jsx": true, "test/x.sh": true, "src/test/java/A.java": true,
		"pkg/testdata/in.txt": true, "web/__tests__/a.js": true, "spec/a_spec.rb": true, "fixtures/a.json": true,
		"a.go": false, "test.go": false, "contest.py": false, "testing/a.go": false, "lib.rs": false,
		"latest.txt": false, "pkg/test": false,
	} {
		if got := IsTest(path, []string{"fixtures/"}); got != want {
			t.Errorf("IsTest(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestSummary(t *testing.T) {
	r := Result{Head: strings.Repeat("a", 40), Base: strings.Repeat("b", 40), Pass: true, Duration: 1840 * time.Millisecond,
		Command: []string{"go", "test", "./..."}}
	want := "- HEAD `aaaaaaa` · base `bbbbbbb` · clean · verify **PASS** 1.8s `go test ./...`"
	if got := Summary(r); got != want {
		t.Errorf("Summary = %q\nwant      %q", got, want)
	}
	r.Pass, r.Dirty = false, true
	if got := Summary(r); !strings.Contains(got, "dirty — not evidence · verify **FAIL**") {
		t.Errorf("Summary = %q", got)
	}
}
