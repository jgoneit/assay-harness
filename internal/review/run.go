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

var Reviewers = []string{"claude", "codex"} // standalone CLI reviewer names allowed by review
var Timeout = 10 * time.Minute              // how long one reviewer may run; tests lower it

type RunOptions struct {
	Dir, Base, Context string    // start dir, --base ("" = verify rule), --context abs path ("" = none)
	Reviewers          []string  // --reviewer values in order; empty means the config's reviewers
	Stderr             io.Writer // warnings
}

type Outcome struct {
	Reviewer, Status, Output string // Status: "ok", "waived", or "unavailable: <reason>"
}

type Report struct {
	Path, Head, Base string // Path is the report file, "" when none was written
	PacketBytes      int
	Outcomes         []Outcome // in the order of the reviewers
	Stats            *verify.ReviewStats
}

// Run runs standalone read-only reviewers against a snapshot of committed HEAD and writes or
// merges their report into <private>/reviews/<tree12>.md.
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
	if r.Base == r.Head {
		return r, verify.ExitRefused, fmt.Errorf("base equals HEAD (%.7s); create a branch or pass --base <commit>", r.Head)
	}
	before, err := gitx.Capture(root)
	tree, terr := gitx.Peel(root, r.Head, "tree")
	private, perr := verify.PrivateDir(root)
	if errors.Is(perr, verify.ErrPrivateDirUsage) {
		return r, verify.ExitUsage, perr
	}
	if err = cmp.Or(err, terr, perr); err != nil || before.Head != r.Head {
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
	merged := mergeExistingReport(path, r)
	if err = verify.WriteFile(path, formatReport(merged)); err != nil {
		return r, verify.ExitChanged, err
	}
	r.Path = path
	if slices.ContainsFunc(r.Outcomes, func(x Outcome) bool { return x.Status == "ok" }) {
		return r, verify.ExitPass, nil
	}
	return r, verify.ExitChanged, errors.New("all reviewers unavailable")
}

// mergeExistingReport preserves prior reviewer outcomes for the exact same (Head, Base)
// so sequential single-reviewer runs accumulate instead of overwriting one another.
func mergeExistingReport(path string, cur Report) Report {
	b, err := os.ReadFile(path)
	if err != nil {
		return cur
	}
	prefix := fmt.Sprintf("HEAD `%s`\nbase `%s`\n", cur.Head, cur.Base)
	s := string(b)
	if !strings.HasPrefix(s, prefix) {
		return cur
	}
	prior := parseReportOutcomes(s)
	if len(prior) == 0 {
		return cur
	}
	replaced := make(map[string]bool, len(cur.Outcomes))
	for _, o := range cur.Outcomes {
		replaced[o.Reviewer] = true
	}
	var combined []Outcome
	for _, p := range prior {
		if !replaced[p.Reviewer] {
			combined = append(combined, p)
		}
	}
	combined = append(combined, cur.Outcomes...)
	cur.Outcomes = combined
	if cur.Stats == nil {
		header, _, _ := strings.Cut(s, "\n\n")
		if st, ok := verify.ParseReviewStats(header); ok {
			cur.Stats = &st
		}
	}
	return cur
}

func parseReportOutcomes(s string) []Outcome {
	header, rest, hasBody := strings.Cut(s, "\n\n## ")
	statusByName := map[string]string{}
	var order []string
	for _, line := range strings.Split(header, "\n") {
		if !strings.HasPrefix(line, "| ") || strings.HasPrefix(line, "| reviewer |") || strings.HasPrefix(line, "| --- |") {
			continue
		}
		trimmed := strings.TrimSuffix(strings.TrimPrefix(line, "| "), " |")
		name, status, ok := strings.Cut(trimmed, " | ")
		if !ok || name == "" {
			continue
		}
		statusByName[name] = status
		order = append(order, name)
	}
	bodyByName := map[string]string{}
	if hasBody && len(order) > 0 {
		lines := strings.Split("## "+rest, "\n")
		cur := ""
		var curLines []string
		nextIdx := 0
		flush := func() {
			if cur == "" {
				return
			}
			body := strings.TrimLeft(strings.Join(curLines, "\n"), "\r\n")
			bodyByName[cur] = strings.TrimRight(body, "\r\n")
		}
		for i, line := range lines {
			if nextIdx < len(order) && line == "## "+order[nextIdx] && (i == 0 || lines[i-1] == "") {
				flush()
				cur = order[nextIdx]
				nextIdx++
				curLines = nil
				continue
			}
			if cur != "" {
				curLines = append(curLines, line)
			}
		}
		flush()
	}
	out := make([]Outcome, 0, len(order))
	for _, name := range order {
		body := bodyByName[name]
		if body == "(unavailable)" {
			body = ""
		}
		out = append(out, Outcome{Reviewer: name, Status: statusByName[name], Output: body})
	}
	return out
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
	cmd.Env = append(os.Environ(), "GIT_DIR="+os.DevNull)
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	err := cmd.Run()
	if cmd.Process != nil {
		_ = cmd.Cancel()
	}
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	if err != nil {
		reason := err.Error()
		if ee, ok := errors.AsType[*exec.ExitError](err); ok && ee.ExitCode() >= 0 {
			reason = fmt.Sprintf("exit %d", ee.ExitCode())
		}
		var lines []string
		for l := range strings.SplitSeq(stderr.String(), "\n") {
			if l = strings.TrimSpace(l); l != "" {
				lines = append(lines, l)
			}
		}
		if len(lines) > 0 {
			reason = lines[len(lines)-1]
			if len(lines) > 1 {
				prev := lines[len(lines)-2]
				if len(reason)+len(prev)+4 <= 180 {
					reason = reason + " (" + prev + ")"
				}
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
	fmt.Fprintf(&b, "HEAD `%s`\nbase `%s`\npacket %d bytes\n", r.Head, r.Base, r.PacketBytes)
	if r.Stats != nil {
		fmt.Fprintf(&b, "rounds %d · fixed %d · rejected %d · deferred %d · duplicate %d\n",
			r.Stats.Rounds, r.Stats.Fixed, r.Stats.Rejected, r.Stats.Deferred, r.Stats.Duplicate)
	}
	b.WriteString("\n| reviewer | status |\n| --- | --- |\n")
	flat := strings.NewReplacer("|", "/", "\r\n", " ", "\n", " ", "\r", " ")
	for _, o := range r.Outcomes {
		fmt.Fprintf(&b, "| %s | %s |\n", o.Reviewer, flat.Replace(o.Status))
		fmt.Fprintf(&body, "\n## %s\n\n%s\n", o.Reviewer, cmp.Or(strings.TrimRight(o.Output, "\r\n"), "(unavailable)"))
	}
	return append(b.Bytes(), body.Bytes()...)
}
