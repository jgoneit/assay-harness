package review

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jgoneit/assay-harness/internal/verify"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// setMax lowers or raises the packet limit for one test.
func setMax(t *testing.T, n int) {
	old := MaxBytes
	MaxBytes = n
	t.Cleanup(func() { MaxBytes = old })
}

func second[T any](_ T, err error) error { return err }

func newRepo(t *testing.T) string {
	t.Helper()
	root, dir := t.TempDir(), t.TempDir()
	write(t, root, "gitconfig", "")
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "")
			os.Unsetenv(k)
		}
	}
	for k, v := range map[string]string{
		"HOME": root, "XDG_CONFIG_HOME": root, "GIT_CONFIG_GLOBAL": filepath.Join(root, "gitconfig"), "GIT_CONFIG_NOSYSTEM": "1", "GIT_ATTR_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME": "T", "GIT_AUTHOR_EMAIL": "t@example.com", "GIT_AUTHOR_DATE": "2026-01-01T00:00:00Z",
		"GIT_COMMITTER_NAME": "T", "GIT_COMMITTER_EMAIL": "t@example.com", "GIT_COMMITTER_DATE": "2026-01-01T00:00:00Z",
	} {
		t.Setenv(k, v)
	}
	git(t, dir, "init", "-q", "--template=", "-b", "main")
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

func write(t *testing.T, dir string, kv ...string) {
	t.Helper()
	for i := 0; i < len(kv); i += 2 {
		p := filepath.Join(dir, kv[i])
		must(t, os.MkdirAll(filepath.Dir(p), 0o755))
		must(t, os.WriteFile(p, []byte(kv[i+1]), 0o644))
	}
}

func commit(t *testing.T, dir, msg string, kv ...string) string {
	t.Helper()
	write(t, dir, kv...)
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-qm", msg)
	return git(t, dir, "rev-parse", "HEAD")
}

func TestPacket(t *testing.T) {
	dir, ctxDir := newRepo(t), t.TempDir()
	base := commit(t, dir, "base", "a.go", "package a\n", "a_test.go", "package a\n", "old.go", "old\n", "go.sum", "mod v1\n", "REVIEW.md", "base review")
	git(t, dir, "mv", "old.go", "new.go")
	head := commit(t, dir, "head", "a.go", "package a\nvar X = 1\n", "a_test.go", "package a\n// test\n",
		"bin.dat", "\x00\x01\x02", "go.sum", "mod v1\nLOCK_BODY_SECRET\nmore\n", "REVIEW.md", "head review")
	write(t, dir, "REVIEW.md", "worktree review", verify.Private+"/brief.md", "brief text")
	write(t, ctxDir, "ctx.md", "context notes")

	opt := Options{Root: dir, Base: base, Head: head, Context: filepath.Join(ctxDir, "ctx.md")}
	p1, err := Packet(opt)
	must(t, err)
	if p2, err := Packet(opt); err != nil || !bytes.Equal(p1, p2) {
		t.Fatalf("non-deterministic packet (err=%v)", err)
	}
	s, prev := string(p1), len(instructions)
	if !strings.HasPrefix(s, instructions) {
		t.Fatal("packet does not start with instructions")
	}
	for _, h := range []string{"\n## REVIEW.md\n\n", "\n## Brief\n\n", "\n## Context\n\n", "\n## Changed files\n\n", "\n## Test diff\n\n", "\n## Other diff\n\n"} {
		if i := strings.Index(s[prev:], h); i < 0 {
			t.Fatalf("heading %q missing or out of order", h)
		} else {
			prev += i + len(h)
		}
	}
	_, rest, _ := strings.Cut(s, "\n## Changed files\n\n")
	changed, rest, _ := strings.Cut(rest, "\n## Test diff\n\n")
	testDiff, otherDiff, _ := strings.Cut(rest, "\n## Other diff\n\n")
	if !strings.Contains(s, "head review\n") || strings.Contains(s, "worktree review") || !strings.Contains(s, "brief text\n") || !strings.Contains(s, "context notes\n") {
		t.Errorf("unexpected REVIEW.md/Brief/Context:\n%s", s)
	}
	if want := "- REVIEW.md +1/-1\n- a.go +1/-0\n- a_test.go +1/-0 [test]\n- bin.dat +0/-0\n- go.sum +2/-0\n- new.go +1/-0\n- old.go +0/-1\n"; changed != want {
		t.Errorf("Changed files =\n%q\nwant\n%q", changed, want)
	}
	if !strings.Contains(testDiff, "diff --git a/a_test.go b/a_test.go") || strings.Contains(testDiff, "a.go") || strings.Contains(testDiff, "```") ||
		!strings.Contains(otherDiff, "diff --git a/a.go b/a.go") || !strings.Contains(otherDiff, "go.sum +2/-0 omitted\n") ||
		strings.Contains(otherDiff, "LOCK_BODY_SECRET") || strings.Contains(otherDiff, "a_test.go") || strings.Contains(otherDiff, "```") {
		t.Errorf("bad diffs:\nTEST:\n%s\nOTHER:\n%s", testDiff, otherDiff)
	}
	git(t, dir, "rm", "-qf", "REVIEW.md")
	noRev := commit(t, dir, "drop review")
	write(t, dir, "REVIEW.md", "untracked")
	must(t, os.Remove(filepath.Join(dir, verify.Private, "brief.md")))
	empty, err := Packet(Options{Root: dir, Base: noRev, Head: noRev})
	must(t, err)
	if es := string(empty); strings.Contains(es, "## REVIEW.md") || strings.Contains(es, "## Brief") || strings.Contains(es, "## Context") || strings.Count(es, "\n(none)\n") != 3 {
		t.Errorf("unexpected empty packet:\n%s", es)
	}
	for _, bad := range []Options{
		{Root: dir, Base: base, Head: "no-such-head"}, {Root: dir, Base: base, Head: head, Context: filepath.Join(t.TempDir(), "missing")},
	} {
		if _, err := Packet(bad); err == nil {
			t.Errorf("Packet(%+v): expected error", bad)
		}
	}
}

func TestPacketTextconv(t *testing.T) {
	dir, marker := newRepo(t), filepath.Join(t.TempDir(), "ran")
	base := commit(t, dir, "base", ".gitattributes", "*.txt diff=evil\n", "a.txt", "one\n")
	head := commit(t, dir, "head", "a.txt", "two\n")
	git(t, dir, "config", "diff.evil.textconv", "sh -c 'touch "+marker+"; cat \"$1\"' --")
	git(t, dir, "config", "diff.evil.command", "sh -c 'touch "+marker+"'")
	_, err := Packet(Options{Root: dir, Base: base, Head: head})
	must(t, err)
	if setMax(t, 1); !errors.As(second(Packet(Options{Root: dir, Base: base, Head: head})), new(*TooLarge)) {
		t.Fatalf("expected *TooLarge, got %v", err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("diff driver ran external command (stat err=%v)", err)
	}
}

func TestPacketTooLarge(t *testing.T) {
	dir := newRepo(t)
	base := commit(t, dir, "base", "init.txt", "0\n")
	head := commit(t, dir, "many", "c.go", strings.Repeat("c", 500)+"\n", "d.go", strings.Repeat("d", 400)+"\n",
		"b.go", strings.Repeat("b", 300)+"\n", "a.go", strings.Repeat("a", 300)+"\n",
		"e.go", strings.Repeat("e", 200)+"\n", "f.go", strings.Repeat("f", 100)+"\n", "go.sum", strings.Repeat("lock\n", 400))
	setMax(t, 100)
	_, err := Packet(Options{Root: dir, Base: base, Head: head})
	tl, ok := errors.AsType[*TooLarge](err)
	want := []string{"c.go", "d.go", "a.go", "b.go", "e.go"}
	if !ok || tl.Max != 100 || tl.Size <= 100 || len(tl.Largest) != len(want) || !strings.Contains(tl.Error(), "c.go") {
		t.Fatalf("err = %T (%v), want *TooLarge", err, err)
	}
	for i, w := range want {
		if tl.Largest[i].Path != w {
			t.Fatalf("Largest[%d] = %+v, want %s", i, tl.Largest[i], w)
		}
	}
}

func TestPacketLongPaths(t *testing.T) {
	dir := newRepo(t)
	base, kv := commit(t, dir, "base", "init.txt", "0\n"), []string{}
	for i := range 300 { // about 79 KiB of pathspecs: more than one git call
		kv = append(kv, fmt.Sprintf("%s/f%03d.go", strings.Repeat("d", 240), i), "x\n")
	}
	setMax(t, 900_000)
	p, err := Packet(Options{Root: dir, Base: base, Head: commit(t, dir, "many", kv...)})
	if n := strings.Count(string(p), "\ndiff --git "); err != nil || n != 300 {
		t.Fatalf("diffs = %d (%v), want 300", n, err)
	}
}

func TestSnapshot(t *testing.T) {
	dir, outside := newRepo(t), filepath.Join(t.TempDir(), "outside.txt")
	must(t, os.WriteFile(outside, []byte("ok"), 0o644))
	must(t, os.Symlink(outside, filepath.Join(dir, "ext")))
	head := commit(t, dir, "init", "a.go", "committed\n")
	write(t, dir, "a.go", "dirty\n", "untracked.txt", "x\n")
	src, cleanup, err := Snapshot(dir, head, []byte("packet-body"))
	must(t, err)
	for p, want := range map[string]string{"a.go": "committed\n", PacketPath: "packet-body"} {
		if b, err := os.ReadFile(filepath.Join(src, p)); err != nil || string(b) != want {
			t.Errorf("%s = %q (%v), want %q", p, b, err, want)
		}
	}
	for _, p := range []string{".git", "untracked.txt"} {
		if _, err := os.Lstat(filepath.Join(src, p)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s present in snapshot", p)
		}
	}
	for _, p := range []string{"new.txt", "a.go", PacketPath} {
		if os.WriteFile(filepath.Join(src, p), []byte("x"), 0o644) == nil {
			t.Errorf("writing %s under snapshot succeeded", p)
		}
	}
	if fi, err := os.Stat(outside); err != nil || fi.Mode()&0o200 == 0 || os.WriteFile(outside, []byte("w"), 0o644) != nil {
		t.Fatalf("symlink target lost write permission (err=%v)", err)
	}
	must(t, cleanup())
	if _, err := os.Stat(filepath.Dir(src)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("snapshot folder still exists: %v", err)
	}
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	hidden := commit(t, dir, "clash", PacketPath, "clash", ".gitattributes", "/.assay-harness/PACKET.md export-ignore\n")
	if _, _, err := Snapshot(dir, hidden, []byte("pkt")); err == nil {
		t.Fatal("Snapshot with PacketPath at head, hidden by export-ignore: expected error")
	}
	git(t, dir, "rm", "-q", "--cached", PacketPath)
	git(t, dir, "update-index", "--add", "--cacheinfo", "160000,"+hidden+","+PacketPath)
	git(t, dir, "commit", "-qm", "submodule at the packet path")
	if _, _, err := Snapshot(dir, git(t, dir, "rev-parse", "HEAD"), []byte("pkt")); err == nil {
		t.Fatal("Snapshot with a submodule at PacketPath: expected error")
	}
	linked := newRepo(t) // HEAD tracks a link in the private folder: the report would follow it into docs/
	must(t, errors.Join(os.Mkdir(filepath.Join(linked, verify.Private), 0o755), os.Symlink("../docs", filepath.Join(linked, verify.Private, "reviews"))))
	if _, _, err := Snapshot(linked, commit(t, linked, "committed private link", "a.go", "x\n"), nil); err == nil {
		t.Fatal("Snapshot of a HEAD that tracks .assay-harness/reviews: expected error")
	}
	if left, err := os.ReadDir(tmp); err != nil || len(left) != 0 {
		t.Fatalf("a failed Snapshot left %v (%v)", left, err)
	}
}

func TestOrigin(t *testing.T) {
	dir := newRepo(t)
	commit(t, dir, "init", "a.go", "v1\n")
	o0, err := Capture(dir)
	must(t, err)
	check := func(name string, want bool) {
		if o, err := Capture(dir); err != nil || o0.Same(o) != want {
			t.Errorf("%s: Same = %v (err=%v), want %v", name, o0.Same(o), err, want)
		}
	}
	check("unchanged", true)
	write(t, dir, verify.Private+"/brief.md", "b")
	check("private", true)
	write(t, dir, "u.txt", "u")
	check("untracked", false)
	must(t, os.Remove(filepath.Join(dir, "u.txt")))
	write(t, dir, "a.go", "v2\n")
	check("edited", false)
	commit(t, dir, "v2")
	check("commit", false)
}
