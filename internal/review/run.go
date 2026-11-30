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

var Reviewers = []string{"claude", "codex", "agy"} // reviewer names §7-1 allows
var Timeout = 10 * time.Minute                     // how long one reviewer may run (§7-8); tests lower it

type RunOptions struct {
	Dir, Base, Context string    // start dir, --base ("" = verify rule), --context abs path ("" = none)
	Reviewers          []string  // --reviewer values in order; empty means the config's reviewers
	MaxBytes           int       // --max-bytes, 0 for the default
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
		return r, gitFailure(err), fmt.Errorf("not inside a git work tree: %w", err)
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
	if r.Head, err = gitx.Commit(root, "HEAD"); err == nil {
		r.Base, err = verify.ResolveBase(root, r.Head, o.Base)
	}
	if err != nil {
		return r, gitFailure(err), err
	}
	before, err := Capture(root)
	tree, terr := gitx.Tree(root, r.Head)
	if err = cmp.Or(err, terr); err != nil {
		return r, verify.ExitChanged, err
	}
	if len(before.Status) > 0 && o.Stderr != nil {
		fmt.Fprintln(o.Stderr, "warning: uncommitted changes exist; only committed HEAD is reviewed")
	}
	packet, err := Packet(Options{Root: root, Base: r.Base, Head: r.Head, Context: o.Context, MaxBytes: o.MaxBytes})
	if _, ok := errors.AsType[*gitx.Error](err); ok {
		return r, verify.ExitChanged, err
	}
	if err != nil {
		return r, verify.ExitUsage, err
	}
	r.PacketBytes = len(packet)
	src, cleanup, err := Snapshot(root, r.Head, packet)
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
	if after, err := Capture(root); err != nil || !before.Same(after) {
		return r, verify.ExitChanged, cmp.Or(err, errors.New("the review changed the original repository"))
	}
	path := filepath.Join(root, verify.Private, "reviews", tree[:min(len(tree), 12)]+".md")
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err = os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		if err = os.WriteFile(tmp, formatReport(r), 0o644); err == nil {
			err = os.Rename(tmp, path)
		}
	}
	if err != nil {
		_ = os.Remove(tmp)
		return r, verify.ExitChanged, err
	}
	r.Path = path
	if slices.ContainsFunc(r.Outcomes, func(x Outcome) bool { return x.Status == "ok" }) {
		return r, verify.ExitPass, nil
	}
	return r, verify.ExitChanged, errors.New("all reviewers unavailable")
}

func gitFailure(err error) int {
	if e, ok := errors.AsType[*gitx.Error](err); ok && e.ExitCode == -1 {
		return verify.ExitChanged
	}
	return verify.ExitRefused
}

func runReviewer(name, src string, packet []byte, timeout time.Duration) Outcome {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	codexOut := filepath.Join(filepath.Dir(src), "codex.md")
	args := map[string][]string{
		"claude": {"-p", "--tools", "Read,Grep,Glob", "--permission-mode", "dontAsk", "--no-session-persistence", "--disable-slash-commands"},
		"codex":  {"exec", "--ignore-user-config", "--ignore-rules", "-s", "read-only", "--ephemeral", "--skip-git-repo-check", "-C", src, "-c", `web_search="disabled"`, "-o", codexOut, "-"},
		"agy":    {"-p", "Read " + PacketPath + " in the current folder and follow its instructions. Reply only with your review.", "--sandbox", "--disable-slash-commands", "--print-timeout", "600s"},
	}[name]
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.WaitDelay, cmd.SysProcAttr = src, &stdout, &stderr, time.Second, &syscall.SysProcAttr{Setpgid: true}
	if name != "agy" {
		cmd.Stdin = bytes.NewReader(packet)
	}
	cmd.Cancel = func() error {
		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); !errors.Is(err, syscall.ESRCH) {
			return err
		}
		return os.ErrProcessDone
	}
	if err := cmd.Run(); err != nil {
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
	out, err := stdout.Bytes(), error(nil)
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
		ans := "(unavailable)"
		if o.Status == "ok" && strings.TrimSpace(o.Output) != "" {
			ans = strings.TrimRight(o.Output, "\r\n")
		}
		fmt.Fprintf(&body, "\n## %s\n\n%s\n", o.Reviewer, ans)
	}
	return append(b.Bytes(), body.Bytes()...)
}
