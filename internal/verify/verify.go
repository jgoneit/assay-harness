// Package verify runs verification and baseline commands on clean commits, computes
// deterministic base-vs-HEAD deltas, validates brief references, and updates the brief's facts block.
package verify

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/jgoneit/assay-harness/internal/baseline"
	"github.com/jgoneit/assay-harness/internal/gitx"
)

// Version is the semantic version reported by the CLI and verified against plugin manifests.
const Version = "0.2.1"

// Exit codes of assay-harness verify, baseline, and brief (docs/design.md §5).
const (
	ExitPass    = 0 // the command exited 0 and left the repository as it was
	ExitFail    = 1 // the command exited nonzero/signal, or HEAD has no passing verify record
	ExitUsage   = 2 // usage/config/baseline-record error, missing facts markers, or the command could not start
	ExitRefused = 3 // not a repository, no usable base, base equals HEAD, or a dirty work tree
	ExitChanged = 4 // the command changed the repository, or git could not run
)

// ErrPrivateDirUsage marks an invalid ASSAY_HARNESS_DIR environment configuration.
var ErrPrivateDirUsage = errors.New("ASSAY_HARNESS_DIR must be an absolute path")

// PrivateDir returns the private storage folder for brief.md, baselines/, and reviews/.
func PrivateDir(root string) (string, error) {
	if env := os.Getenv("ASSAY_HARNESS_DIR"); env != "" {
		if !filepath.IsAbs(env) {
			return "", fmt.Errorf("%w: %q", ErrPrivateDirUsage, env)
		}
		gd, err := gitx.Run(root, "rev-parse", "--git-dir")
		if err != nil {
			return "", err
		}
		p := strings.TrimRight(string(gd), "\r\n")
		if !filepath.IsAbs(p) {
			p = filepath.Join(root, p)
		}
		if real, rerr := filepath.EvalSymlinks(p); rerr == nil {
			p = real
		}
		sum := sha256.Sum256([]byte(filepath.Clean(p)))
		return filepath.Join(env, hex.EncodeToString(sum[:])[:16]), nil
	}
	out, err := gitx.Run(root, "rev-parse", "--git-path", "assay-harness")
	p := strings.TrimRight(string(out), "\r\n")
	if err == nil && !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	return p, err
}

// Options are the inputs of one verify run.
type Options struct {
	Dir, Base, Lang string
	Command         []string
	Stdout, Stderr  io.Writer
}

// BaselineOptions are the inputs of one baseline capture run.
type BaselineOptions struct {
	Dir, Base      string
	Worktree       bool
	Command        []string
	Stdout, Stderr io.Writer
}

// Counts are the paths and line totals of one change group.
type Counts struct {
	Paths, Shrunk  []string
	Added, Deleted int
}

// ReviewStats holds imported clean-review round and disposition counts when Review is "최신".
type ReviewStats struct {
	Rounds, Fixed, Rejected, Deferred, Duplicate int
}

// Disputed returns the count of findings rejected or deferred rather than fixed.
func (s ReviewStats) Disputed() int { return s.Rejected + s.Deferred }

// Result is what one verify or brief-refresh run observed.
type Result struct {
	Root, RelDir, Head, Base, Tree, Private string
	Event                                   string // "verify" or "brief"
	Command                                 []string
	Pass, Unverified, Observed              bool
	ExitCode                                int
	Duration                                time.Duration
	Baseline                                baseline.Delta
	Other, NewTests, ChangedTests           Counts
	DeletedTests                            Counts
	Review                                  string // "최신", "낡음", or "없음"
	ReviewStats                             ReviewStats
}

type lastVerify struct {
	Head, Base, Tree, RelDir string
	Command                  []string
	Pass                     bool
	ExitCode                 int
	DurationMS               int64
	Baseline                 baseline.Delta
}

// initCleanRun resolves repo context, requires a clean tree with base != HEAD, and tallies diffs.
func initCleanRun(dir, baseRef string, requireCmd []string) (r Result, before gitx.Origin, code int, err error) {
	if r.Root, r.RelDir, code, err = resolveWorkDir(dir); err != nil {
		return r, before, code, err
	}
	if requireCmd != nil {
		if r.Command = requireCmd; len(r.Command) == 0 {
			return r, before, ExitUsage, errors.New("no verification command; give one after --")
		}
	}
	if r.Head, err = gitx.Peel(r.Root, "HEAD", "commit"); err != nil {
		return r, before, GitFailure(err), err
	}
	if r.Base, err = ResolveBase(r.Root, r.Head, baseRef); err != nil {
		return r, before, GitFailure(err), err
	}
	if r.Base == r.Head {
		return r, before, ExitRefused, fmt.Errorf("base equals HEAD (%.7s); create a branch or pass --base <commit>", r.Head)
	}
	if r.Tree, err = gitx.Peel(r.Root, r.Head, "tree"); err != nil {
		return r, before, ExitChanged, err
	}
	if r.Private, err = PrivateDir(r.Root); err != nil {
		if errors.Is(err, ErrPrivateDirUsage) {
			return r, before, ExitUsage, err
		}
		return r, before, ExitChanged, err
	}
	if before, err = gitx.Capture(r.Root); err != nil {
		return r, before, ExitChanged, err
	}
	if len(before.Status) > 0 {
		return r, before, ExitRefused, fmt.Errorf("the work tree has uncommitted changes (%s, ...); commit them first", before.Status[0].Path)
	}
	changes, err := gitx.Changes(r.Root, r.Base, r.Head)
	if err == nil {
		err = r.tally(changes)
	}
	if err != nil {
		return r, before, ExitChanged, err
	}
	return r, before, ExitPass, nil
}

// Run executes the verification command in the caller's repository directory on a clean commit,
// compares failures against any recorded baseline, and persists last-verify.json.
func Run(o Options) (Result, int, error) {
	cmdArg := o.Command
	if cmdArg == nil {
		cmdArg = []string{}
	}
	r, before, code, err := initCleanRun(o.Dir, o.Base, cmdArg)
	r.Event = "verify"
	if err != nil {
		return r, code, err
	}
	baseRec, berr := baseline.Load(baseline.Path(r.Private, r.Base, r.RelDir, r.Command))
	if berr != nil {
		return r, ExitUsage, fmt.Errorf("read baseline record: %w", berr)
	}
	runDir := filepath.Join(r.Root, filepath.FromSlash(r.RelDir))
	exitCode, dur, collector, err := execCheck(runDir, r.Command, o.Stdout, o.Stderr)
	if err != nil {
		return r, ExitUsage, err
	}
	r.ExitCode, r.Duration, r.Observed = exitCode, dur, true
	if after, err := gitx.Capture(r.Root); err != nil || before.Head != r.Head || !before.Same(after) {
		return r, ExitChanged, cmp.Or(err, errors.New("the verification command changed the repository; its result is not evidence"))
	}
	r.Pass = r.ExitCode == 0
	r.Review, r.ReviewStats = ReviewDetails(r.Private, r.Tree, r.Base)
	r.Baseline = baseline.Compare(baseRec, r.Pass, r.ExitCode, collector.Failures(), collector.Truncated() || collector.Aborted())
	_ = saveLastVerify(r)
	if !r.Pass {
		return r, ExitFail, nil
	}
	return r, ExitPass, nil
}

// CaptureBaseline runs a check command at base (in-place or inside an isolated detached worktree)
// and saves its exit code and parsed failure IDs for later verify comparisons.
func CaptureBaseline(o BaselineOptions) (baseline.Record, string, int, error) {
	var rec baseline.Record
	root, relDir, code, err := resolveWorkDir(o.Dir)
	if err != nil {
		return rec, "", code, err
	}
	if len(o.Command) == 0 {
		return rec, "", ExitUsage, errors.New("no baseline command; give one after --")
	}
	head, err := gitx.Peel(root, "HEAD", "commit")
	if err != nil {
		return rec, "", GitFailure(err), err
	}
	private, err := PrivateDir(root)
	if err != nil {
		if errors.Is(err, ErrPrivateDirUsage) {
			return rec, "", ExitUsage, err
		}
		return rec, "", ExitChanged, err
	}
	before, err := gitx.Capture(root)
	if err != nil || before.Head != head {
		return rec, "", ExitChanged, cmp.Or(err, errors.New("HEAD moved while starting baseline"))
	}
	targetBase, code, err := resolveBaselineTarget(root, head, before, o)
	if err != nil {
		return rec, "", code, err
	}

	var exitCode int
	var dur time.Duration
	var collector *baseline.Collector
	var startErr error
	var wtMutated bool

	if o.Worktree {
		wtErr := gitx.WithWorktree(root, targetBase, func(wt string) error {
			runDir := filepath.Join(wt, filepath.FromSlash(relDir))
			if info, serr := os.Stat(runDir); serr != nil || !info.IsDir() {
				startErr = fmt.Errorf("directory %q does not exist at base %.7s", relDir, targetBase)
				return nil
			}
			wtBefore, cerr := gitx.Capture(wt)
			if cerr != nil {
				return cerr
			}
			exitCode, dur, collector, startErr = execCheck(runDir, o.Command, o.Stdout, o.Stderr)
			if startErr == nil {
				if wtAfter, cerr := gitx.Capture(wt); cerr != nil || !wtBefore.Same(wtAfter) {
					wtMutated = true
				}
			}
			return nil
		})
		if wtErr != nil {
			return rec, "", ExitChanged, wtErr
		}
	} else {
		exitCode, dur, collector, startErr = execCheck(filepath.Join(root, filepath.FromSlash(relDir)), o.Command, o.Stdout, o.Stderr)
	}
	if startErr != nil {
		return rec, "", ExitUsage, startErr
	}
	if after, err := gitx.Capture(root); err != nil || !before.Same(after) || wtMutated {
		return rec, "", ExitChanged, cmp.Or(err, errors.New("the baseline command changed the repository; its result is not saved"))
	}
	rec = baseline.Record{
		Base: targetBase, RelDir: relDir, Command: append([]string(nil), o.Command...),
		Pass: exitCode == 0, ExitCode: exitCode, DurationMS: dur.Milliseconds(),
		Failures: collector.Failures(), Truncated: collector.Truncated(), Aborted: collector.Aborted(), OutputHash: collector.SHA256(),
	}
	path := baseline.Path(private, targetBase, relDir, o.Command)
	if err := baseline.Save(path, rec); err != nil {
		return rec, "", ExitChanged, err
	}
	if !rec.Pass {
		return rec, path, ExitFail, nil
	}
	return rec, path, ExitPass, nil
}

func resolveBaselineTarget(root, head string, before gitx.Origin, o BaselineOptions) (string, int, error) {
	if o.Worktree {
		target, err := ResolveBase(root, head, o.Base)
		if err != nil {
			return "", GitFailure(err), err
		}
		if len(before.Status) > 0 && o.Stderr != nil {
			fmt.Fprintln(o.Stderr, "warning: uncommitted changes exist; capturing baseline in temporary worktree at base")
		}
		return target, ExitPass, nil
	}
	if len(before.Status) > 0 {
		return "", ExitRefused, fmt.Errorf("the work tree has uncommitted changes (%s, ...); commit first or pass --worktree", before.Status[0].Path)
	}
	if o.Base == "" {
		return head, ExitPass, nil
	}
	target, err := gitx.Peel(root, o.Base, "commit")
	if err != nil {
		return "", GitFailure(err), fmt.Errorf("unknown base %q: %w", o.Base, err)
	}
	if target != head {
		return "", ExitRefused, fmt.Errorf("HEAD (%.7s) differs from base (%.7s); pass --worktree to capture baseline at base", head, target)
	}
	return target, ExitPass, nil
}

// RefreshBrief refreshes brief.md references and review freshness without re-running tests.
func RefreshBrief(dir, baseRef, lang string) (Result, Refs, int, error) {
	r, _, code, err := initCleanRun(dir, baseRef, nil)
	r.Event = "brief"
	if err != nil {
		return r, Refs{}, code, err
	}
	r.Review, r.ReviewStats = ReviewDetails(r.Private, r.Tree, r.Base)
	if lv, ok := loadLastVerify(r.Private, r.Head, r.Base, r.Tree); ok {
		r.RelDir, r.Command, r.Pass, r.ExitCode, r.Observed = lv.RelDir, lv.Command, lv.Pass, lv.ExitCode, true
		r.Duration, r.Baseline = time.Duration(lv.DurationMS)*time.Millisecond, lv.Baseline
	} else {
		r.Unverified, r.Baseline = true, baseline.Delta{Status: "none"}
	}
	refs, err := BriefLang(filepath.Join(r.Private, "brief.md"), r, lang)
	if err != nil {
		return r, Refs{}, ExitUsage, err
	}
	if r.Unverified || !r.Pass {
		return r, refs, ExitFail, nil
	}
	return r, refs, ExitPass, nil
}

func resolveWorkDir(dir string) (root, relDir string, code int, err error) {
	if dir == "" {
		dir = "."
	}
	out, err := gitx.Run(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", "", GitFailure(err), fmt.Errorf("not inside a git work tree: %w", err)
	}
	root = strings.TrimSpace(string(out))
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return root, ".", ExitPass, nil
	}
	realDir, derr := filepath.EvalSymlinks(absDir)
	if derr != nil {
		realDir = absDir
	}
	realRoot, rerr := filepath.EvalSymlinks(root)
	if rerr != nil {
		realRoot = root
	}
	rel, err := filepath.Rel(realRoot, realDir)
	if err != nil || rel == "" || rel == "." || strings.HasPrefix(rel, "..") {
		return root, ".", ExitPass, nil
	}
	return root, filepath.ToSlash(rel), ExitPass, nil
}

func execCheck(runDir string, command []string, stdout, stderr io.Writer) (int, time.Duration, *baseline.Collector, error) {
	collector := baseline.NewCapture()
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Dir = runDir
	cmd.Stdout = teeWriter(stdout, collector.StdoutWriter())
	cmd.Stderr = teeWriter(stderr, collector.StderrWriter())
	start := time.Now()
	err := cmd.Run()
	var exitErr *exec.ExitError
	exitCode := 0
	switch {
	case err == nil:
	case errors.As(err, &exitErr):
		exitCode = exitErr.ExitCode()
	default:
		return 0, 0, collector, fmt.Errorf("cannot start %s: %w", command[0], err)
	}
	return exitCode, time.Since(start), collector, nil
}

func teeWriter(primary, secondary io.Writer) io.Writer {
	if primary != nil {
		return io.MultiWriter(primary, secondary)
	}
	return secondary
}

func saveLastVerify(r Result) error {
	b, err := json.Marshal(lastVerify{
		Head: r.Head, Base: r.Base, Tree: r.Tree, RelDir: r.RelDir, Command: r.Command,
		Pass: r.Pass, ExitCode: r.ExitCode, DurationMS: r.Duration.Milliseconds(), Baseline: r.Baseline,
	})
	if err != nil {
		return err
	}
	return WriteFile(filepath.Join(r.Private, "last-verify.json"), append(b, '\n'))
}

func loadLastVerify(private, head, base, tree string) (lastVerify, bool) {
	b, err := os.ReadFile(filepath.Join(private, "last-verify.json"))
	if err != nil {
		return lastVerify{}, false
	}
	var lv lastVerify
	if err := json.Unmarshal(b, &lv); err != nil || lv.Head != head || lv.Base != base || lv.Tree != tree {
		return lastVerify{}, false
	}
	return lv, true
}

// GitFailure maps a git startup/signal error to ExitChanged and any other error to ExitRefused.
func GitFailure(err error) int {
	if gitStopped(err) {
		return ExitChanged
	}
	return ExitRefused
}

func gitStopped(err error) bool {
	e, ok := errors.AsType[*gitx.Error](err)
	return ok && e.ExitCode == -1
}

// ResolveBase resolves an explicit ref or falls back to merge-base with default branch refs.
func ResolveBase(root, head, ref string) (string, error) {
	if ref != "" {
		base, err := gitx.Peel(root, ref, "commit")
		if err != nil {
			return "", fmt.Errorf("unknown base %q: %w", ref, err)
		}
		return base, nil
	}
	for _, c := range []string{"origin/HEAD", "origin/main", "main", "origin/master", "master"} {
		_, err := gitx.Peel(root, c, "commit")
		base := ""
		if err == nil {
			base, err = gitx.MergeBase(root, head, c)
		}
		if err == nil {
			return base, nil
		}
		if gitStopped(err) {
			return "", fmt.Errorf("base candidate %s: %w", c, err)
		}
	}
	return "", errors.New("no base: none of origin/HEAD, origin/main, main, origin/master, master shares history with HEAD; pass --base")
}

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
			name = cmp.Or(c.OldPath, c.Path)
			if c.Deleted > c.Added {
				group.Shrunk = append(group.Shrunk, name)
			}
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

// IsTest reports whether a slash-separated repository path is a test file.
func IsTest(path string) bool {
	dirs := strings.Split(path, "/")
	name := dirs[len(dirs)-1]
	if strings.HasSuffix(name, "_test.go") || strings.HasSuffix(name, "_test.py") ||
		strings.HasPrefix(name, "test_") && strings.HasSuffix(name, ".py") ||
		strings.Contains(name, ".test.") || strings.Contains(name, ".spec.") ||
		strings.HasSuffix(name, "Test.java") || strings.HasSuffix(name, "Tests.java") || strings.HasSuffix(name, "IT.java") {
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

// JSON renders the deterministic single-line post-verify hook payload.
func JSON(r Result, refs Refs, code int) []byte {
	t := []Counts{r.NewTests, r.ChangedTests, r.DeletedTests}
	result := map[int]string{ExitPass: "pass", ExitFail: "fail", ExitUsage: "usage", ExitRefused: "refused", ExitChanged: "changed"}[code]
	var exitVal any
	if r.Observed {
		exitVal = r.ExitCode
	}
	briefDoc := map[string]any{"refs": refs.Total, "refs_ok": refs.OK, "unmentioned": len(refs.Unmentioned)}
	if refs.Digest != "" {
		briefDoc["digest"] = refs.Digest
	}
	doc := map[string]any{
		"version": Version, "event": cmp.Or(r.Event, "verify"), "head": r.Head, "base": r.Base, "tree": r.Tree,
		"cwd": cmp.Or(r.RelDir, "."), "command": r.Command, "exit_code": exitVal,
		"result": result, "duration_ms": r.Duration.Milliseconds(), "baseline": cmp.Or(r.Baseline.Status, "none"),
		"other": map[string]int{"files": len(r.Other.Paths), "added": r.Other.Added, "deleted": r.Other.Deleted},
		"tests": map[string]int{
			"new": len(t[0].Paths), "changed": len(t[1].Paths), "deleted": len(t[2].Paths),
			"added": t[0].Added + t[1].Added + t[2].Added, "removed": t[0].Deleted + t[1].Deleted + t[2].Deleted,
		},
		"brief": briefDoc, "review": map[string]string{"최신": "fresh", "낡음": "stale", "없음": "none"}[r.Review],
	}
	if r.Review == "최신" && r.ReviewStats.Rounds > 0 {
		doc["review_stats"] = map[string]int{
			"rounds": r.ReviewStats.Rounds, "fixed": r.ReviewStats.Fixed, "rejected": r.ReviewStats.Rejected,
			"deferred": r.ReviewStats.Deferred, "duplicate": r.ReviewStats.Duplicate, "disputed": r.ReviewStats.Disputed(),
		}
	}
	b, _ := json.Marshal(doc)
	return append(b, '\n')
}

// HookTimeout is how long the post-verify hook may run. Tests lower it.
var HookTimeout = 5 * time.Second

// Hook runs the post-verify hook in repo top with JSON on stdin and kills its process group on timeout.
func Hook(path string, r Result, refs Refs, code int, stderr io.Writer) {
	if path == "" {
		return
	}
	if !filepath.IsAbs(path) {
		fmt.Fprintf(stderr, "assay-harness verify: post-verify hook %q: not an absolute path; not run\n", path)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), HookTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path)
	cmd.Dir, cmd.Stdin = r.Root, bytes.NewReader(JSON(r, refs, code))
	cmd.SysProcAttr, cmd.WaitDelay = &syscall.SysProcAttr{Setpgid: true}, time.Second
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	err := cmd.Run()
	if cmd.Process != nil {
		_ = cmd.Cancel()
	}
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness verify: post-verify hook %q: %v\n", path, err)
	}
}

func (c Counts) String() string { return fmt.Sprintf("%d +%d/-%d", len(c.Paths), c.Added, c.Deleted) }
