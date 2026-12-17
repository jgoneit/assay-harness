package gitx

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// unsetGitEnv removes every inherited GIT_* variable for the test, so a suite started from a Git
// hook (GIT_INDEX_FILE, GIT_CONFIG_PARAMETERS, ...) never reaches the outer repository.
func unsetGitEnv(t *testing.T) {
	t.Helper()
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "")
			must(t, os.Unsetenv(k))
		}
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	unsetGitEnv(t)
	root := t.TempDir()
	cfg := filepath.Join(root, "gitconfig")
	dir := filepath.Join(root, "repo")
	must(t, os.WriteFile(cfg, nil, 0o600))
	must(t, os.MkdirAll(dir, 0o755))
	// HOME and XDG_CONFIG_HOME point into the temp root, so Git finds no user config, global
	// ignore or attributes file; the two NOSYSTEM switches drop the system ones.
	for k, v := range map[string]string{
		"HOME": root, "XDG_CONFIG_HOME": root, "GIT_CONFIG_GLOBAL": cfg,
		"GIT_CONFIG_NOSYSTEM": "1", "GIT_ATTR_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "Test", "GIT_AUTHOR_EMAIL": "test@example.com",
		"GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.com",
		"GIT_AUTHOR_DATE": "2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE": "2026-01-01T00:00:00Z",
	} {
		t.Setenv(k, v)
	}
	gitMust(t, dir, "init", "-q", "--template=", "-b", "main") // no hooks or excludes from the machine
	return dir
}

func gitMust(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func writeFiles(t *testing.T, dir string, kv ...string) {
	t.Helper()
	for i := 0; i < len(kv); i += 2 {
		p := filepath.Join(dir, kv[i])
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(kv[i+1]), 0o644))
	}
}

func commitAll(t *testing.T, dir, msg string) string {
	t.Helper()
	gitMust(t, dir, "add", "-A")
	gitMust(t, dir, "commit", "-q", "-m", msg)
	return gitMust(t, dir, "rev-parse", "HEAD")
}

func commitFile(t *testing.T, dir, rel, content string) string {
	t.Helper()
	writeFiles(t, dir, rel, content)
	return commitAll(t, dir, rel)
}

func isHex40(s string) bool { return len(s) == 40 && strings.Trim(s, "0123456789abcdef") == "" }

func TestPeel(t *testing.T) {
	empty, dir := newRepo(t), newRepo(t)
	writeFiles(t, dir,
		"a.txt", "hello\n",
		"a^{commit}", "not a commit\n",
		"a^{tree}", "not a tree\n",
	)
	wantCommit := commitAll(t, dir, "init")
	gitMust(t, dir, "tag", "-a", "v1", "-m", "release")

	commit, err := Peel(dir, "HEAD", "commit")
	if err != nil || !isHex40(commit) || commit != wantCommit {
		t.Fatalf("Commit(HEAD) = (%q, %v), want 40-hex %q", commit, err, wantCommit)
	}
	tree, err := Peel(dir, "HEAD", "tree")
	if err != nil || !isHex40(tree) || tree == commit {
		t.Fatalf("Tree(HEAD) = (%q, %v), want distinct 40-hex from %q", tree, err, commit)
	}
	if got, err := Peel(dir, "v1", "commit"); err != nil || got != wantCommit {
		t.Fatalf("Commit(v1) = (%q, %v), want %q", got, err, wantCommit)
	}
	for _, tc := range []struct {
		name, dir, rev string
		wantGitErr     bool
	}{
		{"unknown rev", dir, "no-such-rev", true},
		{"empty repo HEAD", empty, "HEAD", true},
		{"leading dash", dir, "--all", true},
		{"negated rev", dir, "^HEAD", false},
		{"blob rev", dir, "HEAD:a.txt", true},
		{"peel path trap", dir, "HEAD:a", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, kind := range []string{"commit", "tree"} {
				_, err := Peel(tc.dir, tc.rev, kind)
				if ge, ok := errors.AsType[*Error](err); err == nil || (tc.wantGitErr && (!ok || ge.ExitCode == 0 || ge.Stderr == "")) {
					t.Errorf("err = %T (%v), want error (gitErr=%v)", err, err, tc.wantGitErr)
				}
			}
		})
	}
}

func TestMergeBase(t *testing.T) {
	for _, tc := range []struct {
		name    string
		setup   func(t *testing.T, dir string) (a, b, want string)
		wantErr bool
	}{
		{"forked branches", func(t *testing.T, dir string) (string, string, string) {
			fork := commitFile(t, dir, "f.txt", "base\n")
			gitMust(t, dir, "checkout", "-q", "-b", "side")
			commitFile(t, dir, "side.txt", "side\n")
			gitMust(t, dir, "checkout", "-q", "main")
			commitFile(t, dir, "main.txt", "main\n")
			return "main", "side", fork
		}, false},
		{"unrelated histories", func(t *testing.T, dir string) (string, string, string) {
			commitFile(t, dir, "a.txt", "a\n")
			gitMust(t, dir, "checkout", "-q", "--orphan", "other")
			gitMust(t, dir, "rm", "-rf", "-q", ".")
			commitFile(t, dir, "b.txt", "b\n")
			return "main", "other", ""
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			a, b, want := tc.setup(t, dir)
			got, err := MergeBase(dir, a, b)
			if tc.wantErr != (err != nil) || (!tc.wantErr && got != want) {
				t.Fatalf("MergeBase(%q, %q) = (%q, %v), want (%q, err=%v)", a, b, got, err, want, tc.wantErr)
			}
		})
	}
}

func TestStatus(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, dir string)
		sub   string
		want  []Entry
	}{
		{"clean", nil, "", nil},
		{"modified tracked", func(t *testing.T, d string) { writeFiles(t, d, "a.txt", "changed\n") }, "", []Entry{{" M", "a.txt", ""}}},
		{"untracked", func(t *testing.T, d string) { writeFiles(t, d, "new.txt", "x\n") }, "", []Entry{{"??", "new.txt", ""}}},
		{"ignored file", func(t *testing.T, d string) { writeFiles(t, d, "skip.log", "log\n") }, "", nil},
		{"path with space", func(t *testing.T, d string) { writeFiles(t, d, "a b.txt", "s\n") }, "", []Entry{{"??", "a b.txt", ""}}},
		{"staged rename", func(t *testing.T, d string) { gitMust(t, d, "mv", "old.txt", "new.txt") }, "", []Entry{{"R ", "new.txt", "old.txt"}}},
		{"from a subfolder, the whole tree", func(t *testing.T, d string) { writeFiles(t, d, "root.txt", "r\n") }, "sub", []Entry{{"??", "root.txt", ""}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			writeFiles(t, dir, ".gitignore", "*.log\n", "a.txt", "a\n", "old.txt", "old\n", "sub/keep.txt", "k\n")
			commitAll(t, dir, "base")
			if tc.setup != nil {
				tc.setup(t, dir)
			}
			got, err := Status(filepath.Join(dir, tc.sub))
			must(t, err)
			if !slices.Equal(got, tc.want) || (tc.want == nil && got != nil) {
				t.Fatalf("Status = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestOrigin(t *testing.T) {
	dir := newRepo(t)
	commitFile(t, dir, "a.go", "v1\n")
	o0, err := Capture(dir)
	must(t, err)
	check := func(name string, want bool) {
		if o, err := Capture(dir); err != nil || o0.Same(o) != want {
			t.Errorf("%s: Same = %v (err=%v), want %v", name, o0.Same(o), err, want)
		}
	}
	check("unchanged", true)
	writeFiles(t, dir, ".git/assay-harness/brief.md", "b")
	check("private", true)
	writeFiles(t, dir, "u.txt", "u")
	check("untracked", false)
	must(t, os.Remove(filepath.Join(dir, "u.txt")))
	writeFiles(t, dir, "a.go", "v2\n")
	check("edited", false)
	commitAll(t, dir, "v2")
	check("commit", false)
}

func TestChanges(t *testing.T) {
	dir := newRepo(t)
	writeFiles(t, dir,
		"del.txt", "gone1\ngone2\n", "mod.txt", "line1\nline2\nline3\n", "mode.txt", "script\n",
		"ren_edit.txt", "a\nb\nc\nd\ne\n", "ren_same.txt", "same1\nsame2\nsame3\n",
		"type.txt", "regular\n", "with space.txt", "s1\n", "with\ttab.txt", "t1\n",
	)
	base := commitAll(t, dir, "base")

	gitMust(t, dir, "rm", "-q", "del.txt")
	must(t, os.Chmod(filepath.Join(dir, "mode.txt"), 0o755))
	gitMust(t, dir, "mv", "ren_edit.txt", "ren_edit_new.txt")
	gitMust(t, dir, "mv", "ren_same.txt", "ren_same_new.txt")
	must(t, os.Remove(filepath.Join(dir, "type.txt")))
	must(t, os.Symlink("mod.txt", filepath.Join(dir, "type.txt")))
	writeFiles(t, dir,
		"add.txt", "1\n2\n3\n", "bin.dat", "\x00\x01\x02\x03", "mod.txt", "line1\nLINE2\nline3\n",
		"ren_edit_new.txt", "a\nb\nc\nd\nE\n", "with space.txt", "s1\ns2\n", "with\ttab.txt", "t1\nt2\n",
	)
	head := commitAll(t, dir, "head")

	got, err := Changes(dir, base, head)
	must(t, err)
	want := []Change{
		{Status: 'A', Path: "add.txt", Added: 3},
		{Status: 'A', Path: "bin.dat"},
		{Status: 'D', Path: "del.txt", Deleted: 2},
		{Status: 'M', Path: "mod.txt", Added: 1, Deleted: 1},
		{Status: 'M', Path: "mode.txt"},
		{Status: 'R', Path: "ren_edit_new.txt", OldPath: "ren_edit.txt", Added: 1, Deleted: 1},
		{Status: 'R', Path: "ren_same_new.txt", OldPath: "ren_same.txt"},
		{Status: 'T', Path: "type.txt", Added: 1, Deleted: 1},
		{Status: 'M', Path: "with\ttab.txt", Added: 1},
		{Status: 'M', Path: "with space.txt", Added: 1},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Changes mismatch:\ngot:  %#v\nwant: %#v", got, want)
	}
}

func TestRunError(t *testing.T) {
	unsetGitEnv(t)
	for _, tc := range []struct {
		name, dir string
		wantCode  int
	}{
		{"not a repo", t.TempDir(), 128},
		{"missing dir", filepath.Join(t.TempDir(), "nope"), -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Run(tc.dir, "status")
			ge, ok := errors.AsType[*Error](err)
			if !ok || ge.ExitCode != tc.wantCode || ge.Stderr == "" || !strings.HasPrefix(ge.Error(), "git status: exit ") {
				t.Fatalf("err = %T (%#v), want *Error exit %d", err, err, tc.wantCode)
			}
		})
	}
}

func TestParseChangesErrors(t *testing.T) {
	for _, tc := range []struct {
		name    string
		ns, num []string
	}{
		{"missing in numstat", []string{"A", "a.txt"}, nil},
		{"extra in numstat", nil, []string{"1\t0\ta.txt"}},
		{"bad count", []string{"M", "a.txt"}, []string{"x\t0\ta.txt"}},
		{"half binary", []string{"M", "a.txt"}, []string{"-\t1\ta.txt"}},
		{"rename old mismatch", []string{"R100", "a", "b"}, []string{"0\t0\t", "c", "b"}},
		{"short rename score", []string{"R50", "old", "new"}, []string{"0\t0\t", "old", "new"}},
		{"long rename score", []string{"R1000", "old", "new"}, []string{"0\t0\t", "old", "new"}},
		{"non-digit rename score", []string{"Rabc", "old", "new"}, []string{"0\t0\t", "old", "new"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := parseChanges(tc.ns, tc.num); err == nil {
				t.Fatalf("parseChanges = %#v, want error", got)
			}
		})
	}
}

// TestExportCollisions builds a tree with a link A to an outside folder, a file a/evil.txt, and
// files B and b. On a case-insensitive file system a/ is A and b is B: Export must neither write
// outside dest nor let b overwrite B. On a case-sensitive one it exports all of them.
func TestExportCollisions(t *testing.T) {
	dir, outside, tmp, out := newRepo(t), t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "out")
	writeFiles(t, tmp, "target", outside, "evil", "pwned\n", "one", "one\n", "two", "two\n")
	id := func(name string) string { return gitMust(t, dir, "hash-object", "-w", filepath.Join(tmp, name)) }
	gitMust(t, dir, "update-index", "--add", "--cacheinfo", "120000,"+id("target")+",A", "--cacheinfo", "100644,"+id("evil")+",a/evil.txt",
		"--cacheinfo", "100644,"+id("one")+",B", "--cacheinfo", "100644,"+id("two")+",b")
	gitMust(t, dir, "commit", "-qm", "collide")
	err := Export(dir, "HEAD", out) // refused on a case-insensitive file system
	if left, e := os.ReadDir(outside); e != nil || len(left) != 0 {
		t.Fatalf("Export wrote outside dest: %v (%v)", left, e)
	}
	if b, e := os.ReadFile(filepath.Join(out, "B")); (e == nil || err == nil) && string(b) != "one\n" {
		t.Fatalf("B = %q (%v, export %v): a colliding name overwrote it", b, e, err)
	}
}

func TestExport(t *testing.T) {
	dir, marker := newRepo(t), filepath.Join(t.TempDir(), "ran")
	gitMust(t, dir, "config", "filter.evil.smudge", "sh -c 'touch "+marker+"; tr a-z A-Z'")
	writeFiles(t, dir, ".gitattributes", "a.txt filter=evil\nhidden.txt export-ignore\n",
		"a.txt", "committed\n", "hidden.txt", "kept\n", "sub/run.sh", "#!/bin/sh\n")
	must(t, os.Chmod(filepath.Join(dir, "sub/run.sh"), 0o755))
	must(t, os.Symlink("a.txt", filepath.Join(dir, "link")))
	head := commitAll(t, dir, "init")
	writeFiles(t, dir, "a.txt", "edited\n", "untracked.txt", "nope\n")
	dest := filepath.Join(t.TempDir(), "out")
	must(t, Export(filepath.Join(dir, "sub"), head, dest))
	for p, want := range map[string]string{"a.txt": "committed\n", "hidden.txt": "kept\n", "sub/run.sh": "#!/bin/sh\n"} {
		if b, err := os.ReadFile(filepath.Join(dest, p)); err != nil || string(b) != want {
			t.Errorf("%s = %q (%v), want %q as stored", p, b, err, want)
		}
	}
	fi, err := os.Stat(filepath.Join(dest, "sub/run.sh"))
	link, lerr := os.Lstat(filepath.Join(dest, "link"))
	if target, _ := os.ReadFile(filepath.Join(dest, "link")); err != nil || fi.Mode()&0o111 == 0 || lerr != nil || !link.Mode().IsRegular() || string(target) != "a.txt" {
		t.Errorf("mode lost, or the link is not a file holding its target: %v %v %v %q", fi, err, link, target)
	}
	if _, err := os.Stat(filepath.Join(dest, "untracked.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Error("an uncommitted file was exported")
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Error("the tree's filter attribute ran a program")
	}
	if Export(dir, "--output=/tmp/nope", dest) == nil {
		t.Error("Export with a flag-like rev: expected error")
	}
}

func TestWithWorktreeAndIsAncestor(t *testing.T) {
	dir := newRepo(t)
	base := commitFile(t, dir, "a.txt", "base\n")
	head := commitFile(t, dir, "a.txt", "head\n")

	ok, err := IsAncestor(dir, base, head)
	if err != nil || !ok {
		t.Fatalf("IsAncestor(base, head) = (%v, %v), want (true, nil)", ok, err)
	}
	ok, err = IsAncestor(dir, head, base)
	if err != nil || ok {
		t.Fatalf("IsAncestor(head, base) = (%v, %v), want (false, nil)", ok, err)
	}
	ok, err = IsAncestor(dir, "no-such-commit", head)
	if err != nil || ok {
		t.Fatalf("IsAncestor(unknown, head) = (%v, %v), want (false, nil)", ok, err)
	}

	var seen string
	err = WithWorktree(dir, base, func(wt string) error {
		b, rerr := os.ReadFile(filepath.Join(wt, "a.txt"))
		if rerr != nil {
			return rerr
		}
		seen = string(b)
		return nil
	})
	if err != nil || seen != "base\n" {
		t.Fatalf("WithWorktree = (%q, %v), want (\"base\\n\", nil)", seen, err)
	}
	// Original worktree remains at head with no leftover registered worktrees.
	if b, err := os.ReadFile(filepath.Join(dir, "a.txt")); err != nil || string(b) != "head\n" {
		t.Fatalf("main worktree a.txt = %q (%v)", b, err)
	}
	if wtList := gitMust(t, dir, "worktree", "list", "--porcelain"); strings.Count(wtList, "worktree ") != 1 {
		t.Fatalf("leftover worktrees:\n%s", wtList)
	}
}
