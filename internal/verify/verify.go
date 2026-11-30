// Package verify runs a verification command on a clean commit and reports what Git and the
// command showed: the commit, the base, the changed files split into tests and the rest, and
// whether the command passed without changing the repository.
package verify

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/jgoneit/assay-harness/internal/gitx"
)

// Exit codes of assay-harness verify (docs/design.md §5).
const (
	ExitPass    = 0 // the command exited 0 and left the repository as it was
	ExitFail    = 1 // the command exited nonzero or was killed by a signal
	ExitUsage   = 2 // no command, or the command could not start
	ExitRefused = 3 // not a repository, no usable base, or a dirty work tree
	ExitChanged = 4 // the command changed the repository, or git failed
)

// Private is the top-level folder assay-harness writes to. Changes in it never make the tree dirty.
const Private = ".assay-harness"

// Options are the inputs of one run.
type Options struct {
	Dir            string   // any directory inside the repository
	Base           string   // ref to compare against; "" means origin/HEAD, then main
	AllowDirty     bool     // run even with uncommitted changes; the result is then not evidence
	Command        []string // argv, run without a shell
	TestPaths      []string // extra path prefixes that count as tests
	Stdout, Stderr io.Writer
}

// Counts are the files and lines of one group of changes.
type Counts struct{ Files, Added, Deleted int }

// Result is what one run observed.
type Result struct {
	Root, Head, Base, Tree string
	Dirty, Pass            bool
	ExitCode               int // the command's exit code; -1 when a signal ended it
	Duration               time.Duration
	Other                  Counts
	NewTests               Counts
	ChangedTests           Counts   // test files that existed at base and were modified or renamed
	DeletedTests           Counts   // test files that existed at base and are gone
	TestFiles              []string // the paths behind ChangedTests and DeletedTests
}

// Run verifies once. The code is one of the Exit constants; err explains every code except
// ExitPass and ExitFail.
func Run(o Options) (Result, int, error) {
	var r Result
	if len(o.Command) == 0 {
		return r, ExitUsage, errors.New("no verification command; give one after --")
	}
	root, err := gitx.Run(o.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return r, ExitRefused, fmt.Errorf("not inside a git work tree: %w", err)
	}
	r.Root = strings.TrimSpace(string(root))
	if r.Head, err = gitx.Commit(r.Root, "HEAD"); err != nil {
		return r, ExitRefused, err
	}
	if r.Base, err = resolveBase(r.Root, r.Head, o.Base); err != nil {
		return r, ExitRefused, err
	}
	if r.Tree, err = gitx.Tree(r.Root, r.Head); err != nil {
		return r, ExitChanged, err
	}
	before, err := gitx.Status(r.Root, Private)
	if err != nil {
		return r, ExitChanged, err
	}
	if r.Dirty = len(before) > 0; r.Dirty && !o.AllowDirty {
		return r, ExitRefused, fmt.Errorf("the work tree has uncommitted changes (%s, ...); commit them or pass --allow-dirty", before[0].Path)
	}
	changes, err := gitx.Changes(r.Root, r.Base, r.Head)
	if err != nil {
		return r, ExitChanged, err
	}
	r.tally(changes, o.TestPaths)

	cmd := exec.Command(o.Command[0], o.Command[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Root, o.Stdout, o.Stderr
	start := time.Now()
	err = cmd.Run()
	r.Duration = time.Since(start)
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		r.ExitCode = exitErr.ExitCode()
	default:
		return r, ExitUsage, fmt.Errorf("cannot start %s: %w", o.Command[0], err)
	}

	head, err := gitx.Commit(r.Root, "HEAD")
	if err != nil {
		return r, ExitChanged, err
	}
	after, err := gitx.Status(r.Root, Private)
	if err != nil {
		return r, ExitChanged, err
	}
	if head != r.Head || !slices.Equal(before, after) {
		return r, ExitChanged, errors.New("the verification command changed the repository; its result is not evidence")
	}
	if r.ExitCode != 0 {
		return r, ExitFail, nil
	}
	r.Pass = true
	return r, ExitPass, nil
}

// resolveBase returns the merge base of head and ref, so the diff holds only this branch's
// changes. With no ref it tries origin/HEAD, then main.
func resolveBase(root, head, ref string) (string, error) {
	if ref != "" {
		if _, err := gitx.Commit(root, ref); err != nil {
			return "", fmt.Errorf("unknown base %q: %w", ref, err)
		}
		return gitx.MergeBase(root, head, ref)
	}
	for _, c := range []string{"origin/HEAD", "main"} {
		if _, err := gitx.Commit(root, c); err == nil {
			return gitx.MergeBase(root, head, c)
		}
	}
	return "", errors.New("no base: neither origin/HEAD nor main exists; pass --base")
}

func (r *Result) tally(changes []gitx.Change, extra []string) {
	for _, c := range changes {
		group := &r.Other
		switch {
		case c.Status == 'A' && IsTest(c.Path, extra):
			group = &r.NewTests
		case c.Status == 'D' && IsTest(c.Path, extra):
			group = &r.DeletedTests
		case c.Status != 'A' && c.Status != 'D' && (IsTest(c.Path, extra) || IsTest(c.OldPath, extra)):
			group = &r.ChangedTests
		}
		if group == &r.ChangedTests || group == &r.DeletedTests {
			name := c.Path
			if c.Status == 'R' {
				name = c.OldPath // the test that existed at base
			}
			r.TestFiles = append(r.TestFiles, name)
		}
		group.Files++
		group.Added += c.Added
		group.Deleted += c.Deleted
	}
}

// IsTest reports whether a slash-separated repository path is a test file: a Go, Python,
// JavaScript or TypeScript test name, a file under a test folder, or a path under one of extra.
// Tests written inside product files (such as Rust's #[cfg(test)]) are not detected.
func IsTest(path string, extra []string) bool {
	if path == "" {
		return false
	}
	dirs := strings.Split(path, "/")
	name := dirs[len(dirs)-1]
	if strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_test.py") ||
		strings.HasPrefix(name, "test_") && strings.HasSuffix(name, ".py") ||
		strings.Contains(name, ".test.") || strings.Contains(name, ".spec.") {
		return true
	}
	for _, d := range dirs[:len(dirs)-1] {
		switch d {
		case "test", "tests", "__tests__", "spec", "testdata":
			return true
		}
	}
	for _, p := range extra {
		if p != "" && strings.HasPrefix(path, p) {
			return true
		}
	}
	return false
}

// Summary is the first line of the brief's facts block.
func Summary(r Result, command []string) string {
	state, verdict := "clean", "**FAIL**"
	if r.Dirty {
		state = "dirty — not evidence"
	}
	if r.Pass {
		verdict = "**PASS**"
	}
	return fmt.Sprintf("- HEAD `%.7s` · base `%.7s` · %s · verify %s %.1fs `%s`",
		r.Head, r.Base, state, verdict, r.Duration.Seconds(), strings.Join(command, " "))
}
