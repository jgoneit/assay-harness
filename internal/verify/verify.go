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

	"github.com/jgoneit/assay-harness/internal/config"
	"github.com/jgoneit/assay-harness/internal/gitx"
)

// Exit codes of assay-harness verify (docs/design.md §5).
const (
	ExitPass    = 0 // the command exited 0 and left the repository as it was
	ExitFail    = 1 // the command exited nonzero or was killed by a signal
	ExitUsage   = 2 // no command, a bad .assay-harness.json, or the command could not start
	ExitRefused = 3 // not a repository, no usable base, or a dirty work tree
	ExitChanged = 4 // the command changed the repository, or git could not run
)

// Private is the top-level folder assay-harness writes to. Changes in it never make the tree dirty.
const Private = ".assay-harness"

// Options are the inputs of one run.
type Options struct {
	Dir            string   // any directory inside the repository
	Base           string   // commit to compare against; "" means the merge base with origin/HEAD, then main
	AllowDirty     bool     // run even with uncommitted changes; the result is then not evidence
	Command        []string // argv, run without a shell; empty means the config's verify
	Stdout, Stderr io.Writer
}

// Counts are the files and lines of one group of changes.
type Counts struct{ Files, Added, Deleted int }

// Result is what one run observed.
type Result struct {
	Root, Head, Base, Tree string
	Command                []string // the argv that ran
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
	root, err := gitx.Run(o.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return r, gitFailure(err), fmt.Errorf("not inside a git work tree: %w", err)
	}
	r.Root = strings.TrimSpace(string(root))
	cfg, err := config.Load(r.Root)
	if err != nil {
		return r, ExitUsage, err
	}
	if r.Command = o.Command; len(r.Command) == 0 {
		r.Command = cfg.Verify
	}
	if len(r.Command) == 0 {
		return r, ExitUsage, errors.New("no verification command; give one after -- or set verify in " + config.File)
	}
	if r.Head, err = gitx.Commit(r.Root, "HEAD"); err != nil {
		return r, gitFailure(err), err
	}
	if r.Base, err = resolveBase(r.Root, r.Head, o.Base); err != nil {
		return r, gitFailure(err), err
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
	extra, code, err := testPaths(r.Root, r.Base, cfg)
	if err != nil {
		return r, code, err
	}
	changes, err := gitx.Changes(r.Root, r.Base, r.Head)
	if err == nil {
		err = r.tally(changes, extra)
	}
	if err != nil {
		return r, ExitChanged, err
	}

	cmd := exec.Command(r.Command[0], r.Command[1:]...)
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
		return r, ExitUsage, fmt.Errorf("cannot start %s: %w", r.Command[0], err)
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

// gitFailure is the exit code for a git error before the run: git that could not start is
// exit 4, any other failure (no repository, unknown ref) is a refusal.
func gitFailure(err error) int {
	if e, ok := errors.AsType[*gitx.Error](err); ok && e.ExitCode == -1 {
		return ExitChanged
	}
	return ExitRefused
}

// resolveBase uses an explicit ref as given. Without one it takes the merge base of head with
// origin/HEAD, then with main, so the diff holds only this branch's changes.
func resolveBase(root, head, ref string) (string, error) {
	if ref != "" {
		base, err := gitx.Commit(root, ref)
		if err != nil {
			return "", fmt.Errorf("unknown base %q: %w", ref, err)
		}
		return base, nil
	}
	for _, c := range []string{"origin/HEAD", "main"} {
		if _, err := gitx.Commit(root, c); err != nil {
			continue
		}
		if base, err := gitx.MergeBase(root, head, c); err == nil {
			return base, nil
		}
	}
	return "", errors.New("no base: neither origin/HEAD nor main shares history with HEAD; pass --base")
}

// testPaths joins test_paths from the configuration at head and the one committed at base, so a
// change cannot hide a test by dropping its path from test_paths.
func testPaths(root, base string, head config.Config) ([]string, int, error) {
	listed, err := gitx.Run(root, "ls-tree", "-z", "--name-only", base, "--", config.File)
	if err != nil || len(listed) == 0 {
		return head.TestPaths, ExitChanged, err
	}
	blob, err := gitx.Run(root, "cat-file", "blob", base+":"+config.File)
	if err != nil {
		return nil, ExitChanged, err
	}
	old, err := config.Parse(blob)
	if err != nil {
		return nil, ExitUsage, fmt.Errorf("at base: %w", err)
	}
	return append(old.TestPaths, head.TestPaths...), ExitPass, nil
}

// tally sorts each change by whether it was a test at base and is one at head. A rename into or
// out of the tests counts as git shows it without -M: the old file deleted and the new one
// added, each in full.
func (r *Result) tally(changes []gitx.Change, extra []string) error {
	for _, c := range changes {
		was, is, name := IsTest(c.Path, extra), IsTest(c.Path, extra), c.Path
		switch c.Status {
		case 'A':
			was = false
		case 'D':
			is = false
		case 'R':
			was, name = IsTest(c.OldPath, extra), c.OldPath
		}
		if c.Status == 'R' && was != is {
			split, err := gitx.Unrenamed(r.Root, r.Base, r.Head, c.OldPath, c.Path)
			if err == nil {
				err = r.tally(split, extra)
			}
			if err != nil {
				return err
			}
			continue
		}
		group := &r.Other
		switch {
		case was && is:
			group = &r.ChangedTests
		case was:
			group = &r.DeletedTests
		case is:
			group = &r.NewTests
		}
		if was {
			r.TestFiles = append(r.TestFiles, name)
		}
		group.Files++
		group.Added += c.Added
		group.Deleted += c.Deleted
	}
	return nil
}

// IsTest reports whether a slash-separated repository path is a test file: a Go, Python,
// JavaScript or TypeScript test name, a file under a test folder, or a path under one of extra.
// Tests written inside product files (such as Rust's #[cfg(test)]) are not detected.
func IsTest(path string, extra []string) bool {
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
func Summary(r Result) string {
	state, verdict := "clean", "**FAIL**"
	if r.Dirty {
		state = "dirty — not evidence"
	}
	if r.Pass {
		verdict = "**PASS**"
	}
	return fmt.Sprintf("- HEAD `%.7s` · base `%.7s` · %s · verify %s %.1fs `%s`",
		r.Head, r.Base, state, verdict, r.Duration.Seconds(), strings.Join(r.Command, " "))
}
