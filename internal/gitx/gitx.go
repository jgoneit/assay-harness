// Package gitx runs the user's git CLI and parses its machine-readable output.
package gitx

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
		return nil, wrapError(args, err, stderr.String())
	}
	return stdout.Bytes(), nil
}

func wrapError(args []string, err error, stderr string) *Error {
	e := &Error{Args: append([]string(nil), args...), ExitCode: -1, Stderr: strings.TrimSpace(stderr)}
	if ee, ok := errors.AsType[*exec.ExitError](err); ok {
		e.ExitCode = ee.ExitCode()
	} else if e.Stderr == "" {
		e.Stderr = err.Error()
	}
	return e
}

// MergeBase returns the full SHA of a best common ancestor of a and b.
func MergeBase(dir, a, b string) (string, error) {
	out, err := Run(dir, "merge-base", "--", a, b)
	return strings.TrimSpace(string(out)), err
}

// IsAncestor reports whether ancestor is an ancestor commit of descendant.
// An unknown ancestor returns (false, nil); a git process failure returns an *Error.
func IsAncestor(dir, ancestor, descendant string) (bool, error) {
	sha, err := Peel(dir, ancestor, "commit")
	if err != nil {
		if ge, ok := errors.AsType[*Error](err); ok && ge.ExitCode == -1 {
			return false, err
		}
		return false, nil
	}
	_, err = Run(dir, "merge-base", "--is-ancestor", "--", sha, descendant)
	if err == nil {
		return true, nil
	}
	if ge, ok := errors.AsType[*Error](err); ok && ge.ExitCode == 1 {
		return false, nil
	}
	return false, err
}

// WithWorktree checks out rev into an isolated temporary detached worktree, invokes fn with
// the worktree path, and removes the worktree and temporary folder afterward.
func WithWorktree(root, rev string, fn func(wtDir string) error) (err error) {
	tmp, err := os.MkdirTemp("", "assay-harness-wt-*")
	if err != nil {
		return err
	}
	wt := filepath.Join(tmp, "wt")
	if _, err := Run(root, "worktree", "add", "--detach", "--", wt, rev); err != nil {
		_ = os.RemoveAll(tmp)
		return err
	}
	defer func() {
		_, rmErr := Run(root, "worktree", "remove", "--force", "--", wt)
		err = errors.Join(err, rmErr, os.RemoveAll(tmp))
	}()
	return fn(wt)
}

// Export writes rev's files under dest as git stores them, streaming blobs directly to disk
// so memory stays O(1) even on large repositories. Unlike git archive, no filter, text
// conversion or export attribute applies. A submodule becomes an empty folder. A symbolic
// link becomes a plain file holding its target so no link under dest leads outside it.
func Export(dir, rev, dest string) error {
	toks, err := runZ(dir, "ls-tree", "-r", "-z", "--full-tree", "--end-of-options", rev)
	if err != nil {
		return err
	}
	var ids []string
	var files [][2]string // mode and path
	for _, tok := range toks {
		meta, path, _ := strings.Cut(tok, "\t")
		f := strings.Fields(meta)
		if len(f) != 3 || !filepath.IsLocal(path) {
			return fmt.Errorf("gitx: cannot export %q", path)
		}
		if f[1] == "commit" {
			if err := os.MkdirAll(filepath.Join(dest, path), 0o755); err != nil {
				return err
			}
		} else if f[1] == "blob" {
			ids = append(ids, f[2])
			files = append(files, [2]string{f[0], path})
		}
	}
	if len(files) == 0 {
		return nil
	}
	args := []string{"cat-file", "--batch"}
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return wrapError(args, err, stderr.String())
	}
	writeDone := make(chan error, 1)
	go func() {
		var werr error
		for _, id := range ids {
			if _, werr = io.WriteString(stdin, id+"\n"); werr != nil {
				break
			}
		}
		writeDone <- errors.Join(werr, stdin.Close())
	}()

	br := bufio.NewReaderSize(stdout, 64<<10)
	var copyErr error
	for _, f := range files {
		hdr, rerr := br.ReadString('\n')
		if rerr != nil {
			copyErr = fmt.Errorf("gitx: cannot export %q: %w", f[1], rerr)
			break
		}
		h := strings.Fields(hdr)
		size := int64(-1)
		if len(h) == 3 && h[1] == "blob" {
			size, _ = strconv.ParseInt(h[2], 10, 64)
		}
		if size < 0 {
			copyErr = fmt.Errorf("gitx: cannot export %q", f[1])
			break
		}
		p, mode := filepath.Join(dest, f[1]), os.FileMode(0o644)
		if f[0] == "100755" {
			mode = 0o755
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			copyErr = err
			break
		}
		// O_EXCL refuses overwriting a colliding name on case-insensitive file systems.
		fh, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
		if err != nil {
			copyErr = err
			break
		}
		_, nerr := io.CopyN(fh, br, size)
		cerr := fh.Close()
		if nerr != nil || cerr != nil {
			copyErr = errors.Join(nerr, cerr)
			break
		}
		nl, berr := br.ReadByte()
		if berr != nil || nl != '\n' {
			copyErr = fmt.Errorf("gitx: cannot export %q: bad batch terminator", f[1])
			break
		}
	}
	if copyErr != nil {
		// Kill git if we stopped draining early so Wait and the stdin goroutine never block.
		_ = cmd.Process.Kill()
	}
	waitErr := cmd.Wait()
	werr := <-writeDone
	if copyErr != nil {
		return copyErr
	}
	if waitErr != nil {
		return wrapError(args, waitErr, stderr.String())
	}
	return werr
}

// Peel resolves rev to the full SHA of the object of kind ("commit" or "tree") it names.
func Peel(dir, rev, kind string) (string, error) {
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

// Status lists the whole work tree's changes, untracked files included, from any folder in it.
func Status(dir string) ([]Entry, error) {
	toks, err := runZ(dir, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--", ":(top)")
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

// Origin is what a run must not change in the repository: HEAD's commit and the work tree's status.
type Origin struct {
	Head   string
	Status []Entry
}

// Capture reads dir's Origin.
func Capture(dir string) (o Origin, err error) {
	if o.Head, err = Peel(dir, "HEAD", "commit"); err == nil {
		o.Status, err = Status(dir)
	}
	return o, err
}

func (o Origin) Same(p Origin) bool { return o.Head == p.Head && slices.Equal(o.Status, p.Status) }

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
