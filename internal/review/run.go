package review

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/jgoneit/assay-harness/internal/config"
	"github.com/jgoneit/assay-harness/internal/gitx"
	"github.com/jgoneit/assay-harness/internal/verify"
)

var Reviewers = []string{"claude", "codex"} // reviewer names §7-1 allows
var Timeout = 10 * time.Minute              // how long one reviewer may run (§7-8); tests lower it

type RunOptions struct {
	Dir, Base, Context string    // start dir, --base ("" = verify rule), --context abs path ("" = none)
	Reviewers          []string  // --reviewer values in order; empty means the config's reviewers
	Stderr             io.Writer // warnings
}

type Outcome struct {
	Reviewer, Status, Output string // Status: "ok" or "unavailable: <reason>"; Output "" when unavailable
}

type Report struct {
	Path, Head, Base string // Path is the report file, "" when none was written
	PacketBytes      int
	Outcomes         []Outcome // in the order of the reviewers
}

// Run is assay-harness review (§7). It returns the exit code of §7-10.
func Run(o RunOptions) (r Report, code int, err error) {
	top, err := gitx.Run(o.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return r, verify.GitFailure(err), fmt.Errorf("not inside a git work tree: %w", err)
	}
	root := strings.TrimRight(string(top), "\r\n")
	cfg, err := config.Load(root)
	if err == nil && len(o.Reviewers) > 0 {
		cfg.Reviewers = o.Reviewers
	}
	if err != nil || len(cfg.Reviewers) == 0 {
		return r, verify.ExitUsage, cmp.Or(err, errors.New("no reviewers; pass --reviewer or set reviewers in "+config.File))
	}
	for i, name := range cfg.Reviewers {
		if !slices.Contains(Reviewers, name) || slices.Contains(cfg.Reviewers[:i], name) {
			return r, verify.ExitUsage, fmt.Errorf("invalid or duplicate reviewer %q", name)
		}
	}
	if r.Head, err = gitx.Peel(root, "HEAD", "commit"); err == nil {
		r.Base, err = verify.ResolveBase(root, r.Head, o.Base)
	}
	if err != nil {
		return r, verify.GitFailure(err), err
	}
	before, err := gitx.Capture(root) // the origin a review must not change (§7-6)
	tree, terr := gitx.Peel(root, r.Head, "tree")
	private, perr := verify.PrivateDir(root)
	if err = cmp.Or(err, terr, perr); err != nil || before.Head != r.Head { // a checkout while starting is a change
		return r, verify.ExitChanged, cmp.Or(err, errors.New("HEAD moved while the review was starting"))
	}
	if len(before.Status) > 0 && o.Stderr != nil {
		fmt.Fprintln(o.Stderr, "warning: uncommitted changes exist; only committed HEAD is reviewed")
	}
	packet, err := Packet(Options{Root: root, Base: r.Base, Head: r.Head, Context: o.Context, Brief: filepath.Join(private, "brief.md")})
	if _, ok := errors.AsType[*gitx.Error](err); ok {
		return r, verify.ExitChanged, err
	}
	if err != nil {
		return r, verify.ExitUsage, err
	}
	r.PacketBytes = len(packet)
	src, cleanup, err := Snapshot(root, r.Head)
	if err != nil {
		return r, verify.ExitChanged, err
	}
	defer cleanup()
	timeout := Timeout
	r.Outcomes = make([]Outcome, len(cfg.Reviewers))
	var wg sync.WaitGroup
	for i, name := range cfg.Reviewers {
		wg.Go(func() { r.Outcomes[i] = runReviewer(name, src, packet, timeout) })
	}
	wg.Wait()
	if after, err := gitx.Capture(root); err != nil || !before.Same(after) {
		return r, verify.ExitChanged, cmp.Or(err, errors.New("the review changed the original repository"))
	}
	path := filepath.Join(private, "reviews", tree[:min(len(tree), 12)]+".md")
	if err = verify.WriteFile(path, formatReport(r)); err != nil {
		return r, verify.ExitChanged, err
	}
	r.Path = path
	if slices.ContainsFunc(r.Outcomes, func(x Outcome) bool { return x.Status == "ok" }) {
		return r, verify.ExitPass, nil
	}
	return r, verify.ExitChanged, errors.New("all reviewers unavailable")
}

func runReviewer(name, src string, packet []byte, timeout time.Duration) Outcome {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	codexOut := filepath.Join(filepath.Dir(src), "codex.md")
	args := map[string][]string{
		"claude": {"-p", "--safe-mode", "--restricted", "--strict-mcp-config", "--tools", "Read,Grep,Glob", "--permission-mode", "dontAsk", "--no-session-persistence", "--disable-slash-commands"},
		"codex":  {"exec", "--ignore-user-config", "--ignore-rules", "-s", "read-only", "--ephemeral", "--skip-git-repo-check", "-C", src, "-c", `web_search="disabled"`, "-o", codexOut, "-"},
	}[name]
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.WaitDelay, cmd.SysProcAttr = src, &stdout, &stderr, time.Second, &syscall.SysProcAttr{Setpgid: true}
	cmd.Stdin = bytes.NewReader(packet)
	cmd.Env = append(os.Environ(), "GIT_DIR="+os.DevNull) // git does not look for a repository in the snapshot
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	err := cmd.Run()
	if cmd.Process != nil { // also after a normal exit: a child left behind could write after the origin check
		_ = cmd.Cancel()
	}
	if errors.Is(err, exec.ErrWaitDelay) { // only after a 0 exit: a child held the output open and is killed above
		err = nil
	}
	if err != nil {
		reason := err.Error()
		if ee, ok := errors.AsType[*exec.ExitError](err); ok && ee.ExitCode() >= 0 {
			reason = fmt.Sprintf("exit %d", ee.ExitCode())
		}
		for l := range strings.SplitSeq(stderr.String(), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				reason = l
			}
		}
		if errors.Is(err, context.DeadlineExceeded) || (cmd.Process != nil && errors.Is(ctx.Err(), context.DeadlineExceeded)) {
			reason = "timed out after " + timeout.String()
		}
		return Outcome{Reviewer: name, Status: "unavailable: " + reason}
	}
	out := stdout.Bytes()
	if name == "codex" {
		out, err = os.ReadFile(codexOut)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Outcome{Reviewer: name, Status: "unavailable: " + err.Error()}
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return Outcome{Reviewer: name, Status: "unavailable: empty answer"}
	}
	return Outcome{Reviewer: name, Status: "ok", Output: string(out)}
}

func formatReport(r Report) []byte {
	var b, body bytes.Buffer
	fmt.Fprintf(&b, "HEAD `%s`\nbase `%s`\npacket %d bytes\n\n| reviewer | status |\n| --- | --- |\n", r.Head, r.Base, r.PacketBytes)
	flat := strings.NewReplacer("|", "/", "\r\n", " ", "\n", " ", "\r", " ")
	for _, o := range r.Outcomes {
		fmt.Fprintf(&b, "| %s | %s |\n", o.Reviewer, flat.Replace(o.Status))
		fmt.Fprintf(&body, "\n## %s\n\n%s\n", o.Reviewer, cmp.Or(strings.TrimRight(o.Output, "\r\n"), "(unavailable)"))
	}
	return append(b.Bytes(), body.Bytes()...)
}
