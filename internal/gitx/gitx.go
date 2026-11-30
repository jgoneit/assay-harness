// Package gitx runs the user's git CLI and parses its machine-readable output.
package gitx

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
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
	first, _, _ := strings.Cut(e.Stderr, "\n")
	msg := fmt.Sprintf("git %s: exit %d: %s", strings.Join(e.Args, " "), e.ExitCode, strings.TrimRight(first, "\r"))
	return strings.TrimSuffix(msg, ": ")
}

// Run runs git with args in dir and returns stdout. Any failure is an *Error.
func Run(dir string, args ...string) ([]byte, error) { return run(dir, nil, args...) }

func run(dir string, stdin io.Reader, args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("git", args...)
	cmd.Dir, cmd.Stdin = dir, stdin
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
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

// Commit resolves rev to a full commit SHA.
func Commit(dir, rev string) (string, error) {
	return peel(dir, rev, "commit")
}

// Tree resolves rev to a full tree SHA.
func Tree(dir, rev string) (string, error) {
	return peel(dir, rev, "tree")
}

// MergeBase returns the full SHA of a best common ancestor of a and b.
func MergeBase(dir, a, b string) (string, error) {
	out, err := Run(dir, "merge-base", "--", a, b)
	return strings.TrimSpace(string(out)), err
}

// Export writes rev's files under dest as git stores them. Unlike git archive, no filter,
// text conversion or export attribute of the tree applies, so the tree cannot start a
// program or hide a file. A submodule becomes an empty folder, as in git archive.
// Symbolic links are made last, so no write goes through a link that the tree put
// under dest, even when names collide on a case-insensitive file system.
func Export(dir, rev, dest string) error {
	toks, err := runZ(dir, "ls-tree", "-r", "-z", "--full-tree", "--end-of-options", rev)
	if err != nil {
		return err
	}
	var ids strings.Builder
	var files, links [][2]string // mode and path; target and path
	for _, tok := range toks {
		meta, path, _ := strings.Cut(tok, "\t")
		f := strings.Fields(meta)
		if len(f) != 3 || !filepath.IsLocal(path) {
			return fmt.Errorf("gitx: cannot export %q", path)
		}
		if f[1] == "commit" {
			err = errors.Join(err, os.MkdirAll(filepath.Join(dest, path), 0o755))
		} else if f[1] == "blob" {
			ids.WriteString(f[2] + "\n")
			files = append(files, [2]string{f[0], path})
		}
	}
	out, e := run(dir, strings.NewReader(ids.String()), "cat-file", "--batch")
	for _, f := range files {
		if err = errors.Join(err, e); err != nil {
			return err
		}
		header, rest, _ := bytes.Cut(out, []byte("\n"))
		h := strings.Fields(string(header))
		size := -1
		if len(h) == 3 {
			size, _ = strconv.Atoi(h[2])
		}
		if size < 0 || size >= len(rest) {
			return fmt.Errorf("gitx: cannot export %q", f[1])
		}
		body, p, mode := rest[:size], filepath.Join(dest, f[1]), os.FileMode(0o644)
		if out = rest[size+1:]; f[0] == "100755" {
			mode = 0o755
		}
		if e = os.MkdirAll(filepath.Dir(p), 0o755); e == nil && f[0] == "120000" {
			links = append(links, [2]string{string(body), p})
		} else if e == nil { // O_EXCL: a name taken twice on a case-insensitive file system is an error
			var fh *os.File
			if fh, e = os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode); e == nil {
				_, e = fh.Write(body)
				e = errors.Join(e, fh.Close())
			}
		}
	}
	for _, l := range links {
		if err = errors.Join(err, e); err != nil {
			return err
		}
		e = os.Symlink(l[0], l[1]) // fails when the name is already taken
	}
	return errors.Join(err, e)
}

func peel(dir, rev, kind string) (string, error) {
	sha, err := revParse(dir, rev)
	if err != nil {
		return "", err
	}
	return revParse(dir, sha+"^{"+kind+"}")
}

func revParse(dir, spec string) (string, error) {
	out, err := Run(dir, "rev-parse", "--verify", "--end-of-options", spec)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(out))
	if s == "" || s[0] == '^' {
		return "", fmt.Errorf("gitx: invalid revision %q", spec)
	}
	return s, nil
}

// Entry is one line of git status --porcelain=v1. Orig is set only for renames and copies.
type Entry struct {
	XY, Path, Orig string
}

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
	if err != nil {
		return nil, err
	}
	var entries []Entry
	for i := 0; i < len(toks); i++ {
		r := toks[i]
		if len(r) < 4 || r[2] != ' ' {
			return nil, fmt.Errorf("gitx: bad status %q", r)
		}
		orig := ""
		if strings.ContainsAny(r[:2], "RC") {
			if i+1 >= len(toks) || toks[i+1] == "" {
				return nil, fmt.Errorf("gitx: bad status %q", r)
			}
			orig = toks[i+1]
			i++
		}
		entries = append(entries, Entry{XY: r[:2], Path: r[3:], Orig: orig})
	}
	return entries, nil
}

// Change is one file changed between two commits.
type Change struct {
	Status         byte   // 'A', 'M', 'D', 'R' or 'T'
	Path, OldPath  string // OldPath is set for 'R'
	Added, Deleted int    // both 0 for a binary file
}

// Changes lists files changed from base to head, in git's order, with rename detection (-M).
func Changes(dir, base, head string) ([]Change, error) {
	return changes(dir, base, head, "-M")
}

// Unrenamed lists the changes to paths from base to head without rename detection, so a renamed
// file shows as deleted at its old path and added at its new one.
func Unrenamed(dir, base, head string, paths ...string) ([]Change, error) {
	return changes(dir, base, head, "--no-renames", paths...)
}

func changes(dir, base, head, renames string, paths ...string) ([]Change, error) {
	diff := func(flag string) ([]string, error) {
		args := []string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--no-relative", "-z", renames, flag, "--end-of-options", base, head, "--"}
		for _, p := range paths {
			args = append(args, ":(top,literal)"+p)
		}
		return runZ(dir, args...)
	}
	nsToks, err := diff("--name-status")
	if err != nil {
		return nil, err
	}
	numToks, err := diff("--numstat")
	if err != nil {
		return nil, err
	}
	return parseChanges(nsToks, numToks)
}

func parseChanges(nsToks, numToks []string) ([]Change, error) {
	stats, err := parseNumstat(numToks)
	if err != nil {
		return nil, err
	}
	var changes []Change
	for i := 0; i < len(nsToks); {
		st := nsToks[i]
		var old, path string
		switch {
		case len(st) == 1 && strings.IndexByte("AMDT", st[0]) >= 0 && i+1 < len(nsToks):
			path = nsToks[i+1]
			i += 2
		case isRenameStatus(st) && i+2 < len(nsToks) && nsToks[i+1] != "":
			old = nsToks[i+1]
			path = nsToks[i+2]
			i += 3
		default:
			return nil, fmt.Errorf("gitx: bad name-status %q", st)
		}
		s, ok := stats[path]
		if path == "" || !ok || s.OldPath != old {
			return nil, fmt.Errorf("gitx: diff mismatch for %q (%q)", path, st)
		}
		delete(stats, path)
		changes = append(changes, Change{
			Status:  st[0],
			Path:    path,
			OldPath: old,
			Added:   s.Added,
			Deleted: s.Deleted,
		})
	}
	if len(stats) != 0 {
		return nil, fmt.Errorf("gitx: %d extra numstat paths", len(stats))
	}
	return changes, nil
}

func parseNumstat(toks []string) (map[string]Change, error) {
	stats := make(map[string]Change, len(toks))
	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		a, rest, _ := strings.Cut(tok, "\t")
		d, path, ok := strings.Cut(rest, "\t")
		if !ok {
			return nil, fmt.Errorf("gitx: bad numstat %q", tok)
		}
		var s Change
		if a != "-" || d != "-" { // numstat prints "-" for both counts of a binary file
			add, errA := strconv.Atoi(a)
			del, errD := strconv.Atoi(d)
			if errA != nil || errD != nil || add < 0 || del < 0 {
				return nil, fmt.Errorf("gitx: bad numstat %q", tok)
			}
			s.Added = add
			s.Deleted = del
		}
		if path == "" {
			if i+2 >= len(toks) || toks[i+1] == "" {
				return nil, fmt.Errorf("gitx: bad numstat %q", tok)
			}
			s.OldPath = toks[i+1]
			path = toks[i+2]
			i += 2
		}
		_, dup := stats[path]
		if path == "" || dup {
			return nil, fmt.Errorf("gitx: bad numstat %q", tok)
		}
		stats[path] = s
	}
	return stats, nil
}

// isRenameStatus reports whether st is R followed by a three-digit similarity score.
func isRenameStatus(st string) bool {
	return len(st) == 4 && st[0] == 'R' && strings.Trim(st[1:], "0123456789") == ""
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
