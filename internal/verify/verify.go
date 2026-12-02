// Package verify runs a verification command on a clean commit and reports what Git and the
// command showed: the commit, the base, the changed files split into tests and the rest, and
// whether the command passed without changing the repository.
package verify

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jgoneit/assay-harness/internal/gitx"
)

// Exit codes of assay-harness verify (docs/design.md §5).
const (
	ExitPass    = 0 // the command exited 0 and left the repository as it was
	ExitFail    = 1 // the command exited nonzero or was killed by a signal
	ExitUsage   = 2 // no command, a brief whose facts block cannot be written, or the command could not start
	ExitRefused = 3 // not a repository, no usable base, or a dirty work tree
	ExitChanged = 4 // the command changed the repository, or git could not run
)

// PrivateDir is the folder of the brief and review reports (§5): assay-harness in the Git
// directory, so it is never in the work tree, never committed, and no checkout can put a link there.
func PrivateDir(root string) (string, error) {
	out, err := gitx.Run(root, "rev-parse", "--git-path", "assay-harness")
	p := strings.TrimRight(string(out), "\r\n")
	if err == nil && !filepath.IsAbs(p) {
		p = filepath.Join(root, p) // relative to root, where git ran
	}
	return p, err
}

// Options are the inputs of one run.
type Options struct {
	Dir            string   // any directory inside the repository
	Base           string   // commit to compare against; "" means the merge base with origin/HEAD, then main
	Command        []string // argv, run without a shell
	Stdout, Stderr io.Writer
}

// Counts are the paths and lines of one group of changes.
type Counts struct {
	Paths, Shrunk  []string // Shrunk, for changed tests only: the files that lost more lines than they gained
	Added, Deleted int
}

// Result is what one run observed.
type Result struct {
	Root, Head, Base, Tree string
	Private                string   // PrivateDir(Root)
	Command                []string // the argv that ran
	Pass                   bool
	ExitCode               int // the command's exit code; -1 when a signal ended it
	Duration               time.Duration
	Other                  Counts
	NewTests               Counts
	ChangedTests           Counts // test files that existed at base and were modified or renamed
	DeletedTests           Counts // test files that existed at base and are gone
	Review                 string // the review report for this tree: 최신, 낡음 or 없음 (§5-9)
}

// Run verifies once. The code is one of the Exit constants; err explains every code except
// ExitPass and ExitFail.
func Run(o Options) (Result, int, error) {
	var r Result
	root, err := gitx.Run(o.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return r, GitFailure(err), fmt.Errorf("not inside a git work tree: %w", err)
	}
	r.Root = strings.TrimSpace(string(root))
	if r.Command = o.Command; len(r.Command) == 0 {
		return r, ExitUsage, errors.New("no verification command; give one after --")
	}
	if r.Head, err = gitx.Peel(r.Root, "HEAD", "commit"); err != nil {
		return r, GitFailure(err), err
	}
	if r.Base, err = ResolveBase(r.Root, r.Head, o.Base); err != nil {
		return r, GitFailure(err), err
	}
	if r.Tree, err = gitx.Peel(r.Root, r.Head, "tree"); err == nil {
		r.Private, err = PrivateDir(r.Root)
	}
	if err != nil {
		return r, ExitChanged, err
	}
	before, err := gitx.Capture(r.Root)
	if err != nil {
		return r, ExitChanged, err
	}
	if len(before.Status) > 0 {
		return r, ExitRefused, fmt.Errorf("the work tree has uncommitted changes (%s, ...); commit them first", before.Status[0].Path)
	}
	changes, err := gitx.Changes(r.Root, r.Base, r.Head)
	if err == nil {
		err = r.tally(changes)
	}
	if err != nil {
		return r, ExitChanged, err
	}

	cmd := exec.Command(r.Command[0], r.Command[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = r.Root, o.Stdout, o.Stderr
	start := time.Now()
	err = cmd.Run()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		r.ExitCode = exitErr.ExitCode()
	default:
		return r, ExitUsage, fmt.Errorf("cannot start %s: %w", r.Command[0], err)
	}
	r.Duration = time.Since(start) // only for a command that ran: a zero Duration means it did not

	if after, err := gitx.Capture(r.Root); err != nil || before.Head != r.Head || !before.Same(after) {
		return r, ExitChanged, cmp.Or(err, errors.New("the verification command changed the repository; its result is not evidence"))
	}
	if r.Review = ReviewState(r.Private, r.Tree, r.Base); r.ExitCode != 0 { // after the command, which may write or remove a report
		return r, ExitFail, nil
	}
	r.Pass = true
	return r, ExitPass, nil
}

// GitFailure is the exit code for a git error before the run: git that could not start or was
// killed is exit 4, any other failure (no repository, unknown ref) is a refusal.
func GitFailure(err error) int {
	if gitStopped(err) {
		return ExitChanged
	}
	return ExitRefused
}

// gitStopped reports a git that could not start or was killed: it said nothing about the repository.
func gitStopped(err error) bool {
	e, ok := errors.AsType[*gitx.Error](err)
	return ok && e.ExitCode == -1
}

// ResolveBase uses an explicit ref as given. Without one it takes the merge base of head with
// origin/HEAD, then with main, so the diff holds only this branch's changes. A git that could not
// start or was killed ends the search, since the next candidate would be a different base.
func ResolveBase(root, head, ref string) (string, error) {
	if ref != "" {
		base, err := gitx.Peel(root, ref, "commit")
		if err != nil {
			return "", fmt.Errorf("unknown base %q: %w", ref, err)
		}
		return base, nil
	}
	for _, c := range []string{"origin/HEAD", "main"} {
		_, err := gitx.Peel(root, c, "commit")
		base := ""
		if err == nil {
			base, err = gitx.MergeBase(root, head, c)
		}
		if err == nil {
			return base, nil
		}
		if gitStopped(err) { // not an answer that c is missing or unrelated; another candidate would be a different base
			return "", fmt.Errorf("base candidate %s: %w", c, err)
		}
	}
	return "", errors.New("no base: neither origin/HEAD nor main shares history with HEAD; pass --base")
}

// tally sorts each change by whether it was a test at base and is one at head. A rename into or
// out of the tests counts as git shows it without -M: the old file deleted and the new one
// added, each in full.
func (r *Result) tally(changes []gitx.Change) error {
	for _, c := range changes {
		was, is := IsTest(c.Path), IsTest(c.Path)
		switch c.Status {
		case 'A':
			was = false
		case 'D':
			is = false
		case 'R':
			was = IsTest(c.OldPath)
		}
		if c.Status == 'R' && was != is {
			split, err := gitx.Unrenamed(r.Root, r.Base, r.Head, c.OldPath, c.Path)
			if err == nil {
				err = r.tally(split)
			}
			if err != nil {
				return err
			}
			continue
		}
		group, name := &r.Other, c.Path
		switch {
		case was && is:
			group = &r.ChangedTests
			name = cmp.Or(c.OldPath, c.Path) // the test as it was at base
			group.Shrunk = append(group.Shrunk, map[bool][]string{true: {name}}[c.Deleted > c.Added]...)
		case was:
			group = &r.DeletedTests
		case is:
			group = &r.NewTests
		}
		group.Paths = append(group.Paths, name)
		group.Added += c.Added
		group.Deleted += c.Deleted
	}
	return nil
}

// IsTest reports whether a slash-separated repository path is a test file: a Go, Python,
// JavaScript or TypeScript test name, or a file under a test folder. Tests written inside
// product files (such as Rust's #[cfg(test)]) are not detected.
func IsTest(path string) bool {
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
	return false
}

//go:embed brief.md
var briefTemplate string

// The brief's facts block runs from openMark through closeMark.
const (
	openMark  = "<!-- assay-harness:facts -->"
	closeMark = "<!-- /assay-harness:facts -->"
)

// refPattern is a code span that references lines: `path:line` or `path:first-last`.
var refPattern = regexp.MustCompile(`^([^\s:]+):([0-9]+)(?:-([0-9]+))?$`)

// inline puts a value for the facts block on one line, then defuses any closing marker in it.
func inline(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "\n", " "), closeMark, "<!-- /assay-harness facts -->")
}

// Refs is how many of the brief's references point at lines that exist at HEAD, and which
// changed files outside the tests the brief never names.
type Refs struct {
	Total, OK   int
	Unmentioned []string
}

// Brief rewrites the facts block of the brief at path, creating the brief from the template when
// it is missing. Everything outside the block is kept byte for byte and is what the references
// are checked in; the new file replaces the old one by rename.
func Brief(path string, r Result) (Refs, error) {
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		text, err = []byte(briefTemplate), nil
	}
	if err != nil {
		return Refs{}, err
	}
	before, rest, opened := strings.Cut(string(text), openMark)
	_, after, closed := strings.Cut(rest, closeMark)
	if !opened || !closed {
		return Refs{}, fmt.Errorf("%s has no facts block (%s ... %s)", path, openMark, closeMark)
	}
	refs := checkRefs(r, before+after)
	return refs, WriteFile(path, []byte(before+Facts(r, refs)+after))
}

// WriteFile replaces path through a temporary file and a rename, creating its folder.
func WriteFile(path string, b []byte) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err == nil {
		if err = os.WriteFile(tmp, b, 0o644); err == nil {
			return os.Rename(tmp, path)
		}
	}
	return errors.Join(err, os.Remove(tmp))
}

// checkRefs counts the references in body whose file exists at HEAD and holds the lines named.
func checkRefs(r Result, body string) Refs {
	var refs Refs
	var spans []string // the text between each pair of backticks, in order
	parts := strings.Split(body, "`")
	for i := 1; i+1 < len(parts); i += 2 {
		spans = append(spans, parts[i])
	}
	for _, s := range spans {
		if m := refPattern.FindStringSubmatch(s); m != nil {
			refs.Total++
			blob, err := gitx.Run(r.Root, "cat-file", "blob", r.Head+":"+m[1])
			lines := strings.Count(string(blob), "\n")
			if len(blob) > 0 && blob[len(blob)-1] != '\n' {
				lines++
			}
			first, _ := strconv.Atoi(m[2])
			last, _ := strconv.Atoi(cmp.Or(m[3], m[2]))
			if err == nil && 1 <= first && first <= last && last <= lines {
				refs.OK++
			}
		}
	}
	for _, p := range r.Other.Paths { // named means a whole code span, or one that starts p:
		if !slices.ContainsFunc(spans, func(s string) bool { return s == p || strings.HasPrefix(s, p+":") }) {
			refs.Unmentioned = append(refs.Unmentioned, p)
		}
	}
	return refs
}

// Facts renders the facts block (docs/design.md §5): a line for the person, the command and tests folded.
func Facts(r Result, refs Refs) string {
	verdict := "**실패**"
	if r.Pass {
		verdict = "**통과**"
	}
	return fmt.Sprintf("%s\n**자동 확인** `%.7s` (변경 전 `%.7s`) · 검증 %s %.1f초 · 테스트 외 %d파일 +%d/-%d · "+
		"테스트 추가 %d · 수정 %d%s · 삭제 %d%s · 가리킨 줄 %d/%d 있음 · 브리프에 없는 변경 파일 %d%s · 리뷰 %s\n"+
		"<details><summary>검증 명령과 테스트 파일</summary>\n\n`%s` · 테스트 추가 %s · 수정 %s%s · 삭제 %s\n</details>\n%s",
		openMark, r.Head, r.Base, verdict, r.Duration.Seconds(), len(r.Other.Paths), r.Other.Added, r.Other.Deleted,
		len(r.NewTests.Paths), len(r.ChangedTests.Paths), strings.Replace(quote(r.ChangedTests.Shrunk), " (", " (줄어듦 ", 1), len(r.DeletedTests.Paths), quote(r.DeletedTests.Paths),
		refs.OK, refs.Total, len(refs.Unmentioned), quote(refs.Unmentioned), r.Review, inline(strings.Join(r.Command, " ")), r.NewTests, r.ChangedTests, quote(r.ChangedTests.Paths), r.DeletedTests, closeMark)
}

// ReviewState is §5-9: 최신 when tree's report was made against base and its table has an ok row
// (answers are not read), 낡음 when only other reports exist.
func ReviewState(private, tree, base string) string {
	dir := filepath.Join(private, "reviews")
	b, err := os.ReadFile(filepath.Join(dir, tree[:min(len(tree), 12)]+".md"))
	table, _, _ := strings.Cut(string(b), "\n\n## ")
	head, _, _ := strings.Cut(table, "\n\n") // the lines review writes first: HEAD, base, packet size
	if err == nil && strings.Contains(head+"\n", "\nbase `"+base+"`\n") && strings.Contains(table, " | ok |") {
		return "최신"
	} else if es, _ := os.ReadDir(dir); slices.ContainsFunc(es, func(e os.DirEntry) bool { return strings.HasSuffix(e.Name(), ".md") }) {
		return "낡음"
	}
	return "없음"
}

// JSON is the post-verify hook's document (§5-10): verify's exit as a word and the counts it observed,
// with no path, command, output or brief text. Keys are sorted: the same run gives the same bytes.
func JSON(r Result, refs Refs, code int) []byte {
	t := []Counts{r.NewTests, r.ChangedTests, r.DeletedTests}
	result := map[int]string{ExitPass: "pass", ExitFail: "fail", ExitUsage: "usage", ExitRefused: "refused", ExitChanged: "changed"}[code]
	b, _ := json.Marshal(map[string]any{"head": r.Head, "base": r.Base, "tree": r.Tree, "exit_code": map[bool]any{true: r.ExitCode}[r.Duration > 0], // null: never ran
		"result": result, "duration_ms": r.Duration.Milliseconds(),
		"other": map[string]int{"files": len(r.Other.Paths), "added": r.Other.Added, "deleted": r.Other.Deleted},
		"tests": map[string]int{"new": len(t[0].Paths), "changed": len(t[1].Paths), "deleted": len(t[2].Paths),
			"added": t[0].Added + t[1].Added + t[2].Added, "removed": t[0].Deleted + t[1].Deleted + t[2].Deleted},
		"brief":  map[string]int{"refs": refs.Total, "refs_ok": refs.OK, "unmentioned": len(refs.Unmentioned)},
		"review": map[string]string{"최신": "fresh", "낡음": "stale", "없음": "none"}[r.Review]}) // strings and ints only: no error
	return append(b, '\n')
}

// HookTimeout is how long the post-verify hook may run (§5-10). Tests lower it.
var HookTimeout = 5 * time.Second

// Hook runs the program at path, when one is given, in the repository top (or the current folder
// without one) with JSON(r, refs, code) on stdin and its output discarded. It cannot change the
// result: a relative path, a failure or a timeout is one line on stderr; a timeout kills only it.
func Hook(path string, r Result, refs Refs, code int, stderr io.Writer) {
	ctx, cancel := context.WithTimeout(context.Background(), HookTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path)
	cmd.Dir, cmd.Stdin = r.Root, bytes.NewReader(JSON(r, refs, code))
	err := errors.New("not an absolute path; not run")
	if filepath.IsAbs(path) {
		err = cmd.Run()
	}
	if path != "" && err != nil { // no path, no hook
		fmt.Fprintf(stderr, "assay-harness verify: post-verify hook %q: %v\n", path, err)
	}
}

// String is how many files and how many lines they gained and lost: "2 +10/-3".
func (c Counts) String() string {
	return fmt.Sprintf("%d +%d/-%d", len(c.Paths), c.Added, c.Deleted)
}

// quote lists paths in backticks inside parentheses after a space, or nothing for none.
func quote(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return " (`" + inline(strings.Join(paths, "`, `")) + "`)"
}
