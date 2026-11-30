// Package gitx runs the user's git CLI and parses its machine-readable output.
package gitx

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Error is a git command that failed or exited nonzero.
type Error struct {
	Args     []string // the git arguments, without "git"
	ExitCode int      // -1 when git did not start or was killed by a signal
	Stderr   string   // trimmed
}

func (e *Error) Error() string {
	if first, _, _ := strings.Cut(e.Stderr, "\n"); first != "" {
		return fmt.Sprintf("git %s: exit %d: %s", strings.Join(e.Args, " "), e.ExitCode, strings.TrimRight(first, "\r"))
	}
	return fmt.Sprintf("git %s: exit %d", strings.Join(e.Args, " "), e.ExitCode)
}

// Run runs git with args in dir and returns stdout. Any failure is an *Error.
func Run(dir string, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, &stdout, &stderr
	if err := cmd.Run(); err != nil {
		e := &Error{Args: append([]string(nil), args...), ExitCode: -1, Stderr: strings.TrimSpace(stderr.String())}
		if ee, ok := errors.AsType[*exec.ExitError](err); ok {
			e.ExitCode = ee.ExitCode()
		} else if e.Stderr == "" {
			e.Stderr = err.Error()
		}
		return nil, e
	}
	return stdout.Bytes(), nil
}

// Commit, Tree and MergeBase resolve revisions to full SHAs.
func Commit(dir, rev string) (string, error) { return revParse(dir, rev+"^{commit}") }
func Tree(dir, rev string) (string, error)   { return revParse(dir, rev+"^{tree}") }
func MergeBase(dir, a, b string) (string, error) {
	out, err := Run(dir, "merge-base", "--", a, b)
	return strings.TrimSpace(string(out)), err
}
func revParse(dir, spec string) (string, error) {
	out, err := Run(dir, "rev-parse", "--verify", "--end-of-options", spec)
	if s := strings.TrimSpace(string(out)); err != nil || (s != "" && s[0] != '^') {
		return s, err
	}
	return "", fmt.Errorf("gitx: invalid revision %q", spec)
}

// Entry is one line of git status --porcelain=v1. Orig is set only for renames and copies.
type Entry struct{ XY, Path, Orig string }

// Status lists work-tree changes, untracked files included, excluding top-level paths.
func Status(dir string, exclude ...string) ([]Entry, error) {
	args := []string{"status", "--porcelain=v1", "-z", "--untracked-files=all", "--", ":(top)"}
	for _, p := range exclude {
		if p == "" {
			return nil, errors.New("gitx: empty exclude path")
		}
		args = append(args, ":(top,exclude,literal)"+p)
	}
	toks, err := runZ(dir, args...)
	var entries []Entry
	for i := 0; i < len(toks); i++ {
		r, orig := toks[i], ""
		rc := len(r) >= 4 && strings.ContainsAny(r[:2], "RC")
		if rc && i+1 < len(toks) {
			orig, i = toks[i+1], i+1
		}
		if len(r) < 4 || r[2] != ' ' || (rc && orig == "") {
			return nil, fmt.Errorf("gitx: bad status %q", r)
		}
		entries = append(entries, Entry{r[:2], r[3:], orig})
	}
	return entries, err
}

// Change is one file changed between two commits.
type Change struct {
	Status         byte   // 'A', 'M', 'D', 'R' or 'T'
	Path, OldPath  string // OldPath is set for 'R'
	Added, Deleted int
	Binary         bool // numstat printed "-" for both counts
}

// Changes lists files changed from base to head, in git's order, with rename detection (-M).
func Changes(dir, base, head string) ([]Change, error) {
	var out [2][]string
	var err error
	for i, flag := range [2]string{"--name-status", "--numstat"} {
		if out[i], err = runZ(dir, "diff", "--no-color", "--no-ext-diff", "--no-relative", "-z", "-M", flag, "--end-of-options", base, head, "--"); err != nil {
			return nil, err
		}
	}
	return parseChanges(out[0], out[1])
}
func parseChanges(nsToks, numToks []string) (changes []Change, _ error) {
	stats := make(map[string]Change, len(numToks))
	for i := 0; i < len(numToks); i++ {
		a, rest, _ := strings.Cut(numToks[i], "\t")
		d, path, ok := strings.Cut(rest, "\t")
		add, e1 := strconv.Atoi(a)
		del, e2 := strconv.Atoi(d)
		s := Change{Added: add, Deleted: del, Binary: a == "-" && d == "-"}
		if ok && path == "" && i+2 < len(numToks) && numToks[i+1] != "" {
			s.OldPath, path, i = numToks[i+1], numToks[i+2], i+2
		}
		if _, dup := stats[path]; !ok || path == "" || dup || (!s.Binary && (e1 != nil || e2 != nil || add < 0 || del < 0)) {
			return nil, fmt.Errorf("gitx: bad numstat %q", numToks[i])
		}
		stats[path] = s
	}
	for i := 0; i < len(nsToks); {
		st, old, path := nsToks[i], "", ""
		if len(st) == 1 && strings.IndexByte("AMDT", st[0]) >= 0 && i+1 < len(nsToks) {
			path, i = nsToks[i+1], i+2
		} else if len(st) > 0 && st[0] == 'R' && i+2 < len(nsToks) && nsToks[i+1] != "" {
			old, path, i = nsToks[i+1], nsToks[i+2], i+3
		}
		s, ok := stats[path]
		if path == "" || !ok || s.OldPath != old {
			return nil, fmt.Errorf("gitx: diff mismatch for %q (%q)", path, st)
		}
		delete(stats, path)
		changes = append(changes, Change{st[0], path, old, s.Added, s.Deleted, s.Binary})
	}
	if len(stats) != 0 {
		return nil, fmt.Errorf("gitx: %d extra numstat paths", len(stats))
	}
	return changes, nil
}
func runZ(dir string, args ...string) ([]string, error) {
	out, err := Run(dir, args...)
	if err != nil || len(out) == 0 {
		return nil, err
	}
	if out[len(out)-1] != 0 {
		return nil, errors.New("gitx: unterminated -z output")
	}
	return strings.Split(string(out[:len(out)-1]), "\x00"), nil
}
