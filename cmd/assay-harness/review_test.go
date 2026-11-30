package main

import (
	"bytes"
	"cmp"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jgoneit/assay-harness/internal/review"
)

func read(path string) string { b, _ := os.ReadFile(path); return string(b) } // "" when missing

// TestReview runs assay-harness review (docs/design.md §7) end to end with fake reviewers. PATH
// holds only git, tar, sh and the fakes, so a real claude, codex or agy can never start. A fake
// sees $OUT, a folder outside the repository and the snapshot; $REPO, the original repository;
// and $CAT and $SLEEP, the real programs.
// childGone fails unless the process whose pid a fake wrote to $OUT/child.pid is gone within 5 s.
func childGone(t *testing.T, out, _ string) {
	pid, err := strconv.Atoi(strings.TrimSpace(read(filepath.Join(out, "child.pid"))))
	if err != nil {
		t.Fatal(err)
	}
	for start := time.Now(); syscall.Kill(pid, 0) == nil; time.Sleep(10 * time.Millisecond) {
		if time.Since(start) > 5*time.Second {
			syscall.Kill(pid, syscall.SIGKILL)
			t.Fatalf("child %d of the reviewer is still running", pid)
		}
	}
}

func TestReview(t *testing.T) {
	tools := map[string]string{}
	for _, name := range []string{"git", "tar", "sh", "cat", "sleep"} {
		tools[name], _ = exec.LookPath(name) // before PATH changes; a missing tool fails a case below
	}
	answer := map[string]string{
		"claude": `echo "$*" > "$OUT/claude.args"; "$CAT" > "$OUT/claude.in"; echo NO_FINDINGS`,
		"codex": `echo "$*" > "$OUT/codex.args"; while [ $# -gt 0 ]; do [ "$1" = -o ] && o=$2; shift; done
			"$CAT" > "$OUT/codex.in"; echo NO_FINDINGS > "$o"`,
		"agy": `echo "$*" > "$OUT/agy.args"; "$CAT" .assay-harness/PACKET.md > "$OUT/agy.in"; "$CAT" > "$OUT/agy.stdin"; echo NO_FINDINGS`,
	}
	fails := `echo starting >&2; echo "rate limited: try later" >&2; exit 3`
	one, all := []string{"--reviewer", "claude"}, []string{"--reviewer", "claude", "--reviewer", "codex", "--reviewer", "agy"}
	cases := []struct {
		name    string
		fakes   map[string]string // reviewer name -> script; a reviewer not listed has no executable
		args    []string
		code    int
		rows    []string // "<reviewer>: <status prefix>" on stdout and in the report; none: no report, no stdout
		report  []string // more text the report holds
		stderr  []string
		config  string // untracked .assay-harness.json
		timeout time.Duration
		max     int
		check   func(t *testing.T, out, report string)
	}{
		{name: "success", fakes: answer, args: append(all, "--context", "ctx.md"), rows: []string{"claude: ok", "codex: ok", "agy: ok"},
			report: []string{"## claude\n\nNO_FINDINGS\n", "## codex\n\nNO_FINDINGS\n", "## agy\n\nNO_FINDINGS\n"},
			check: func(t *testing.T, out, report string) {
				in := read(filepath.Join(out, "claude.in"))
				if !strings.Contains(in, "CONTEXT-NOTE") || !strings.Contains(in, "+func A() {}") || !strings.Contains(report, "\npacket "+strconv.Itoa(len(in))+" bytes\n") {
					t.Errorf("claude's stdin lacks the context or the diff, or the report has another size:\n%s", in)
				}
				for _, f := range []string{"codex.in", "agy.in"} {
					if read(filepath.Join(out, f)) != in {
						t.Errorf("%s is not the packet claude read", f)
					}
				}
				if s := read(filepath.Join(out, "agy.stdin")); s != "" {
					t.Errorf("agy stdin = %q, want nothing", s)
				}
				for f, flags := range map[string]string{"claude": "--safe-mode --restricted --strict-mcp-config --tools Read,Grep,Glob --permission-mode dontAsk", "codex": "-s read-only", "agy": "--sandbox"} {
					if s := read(filepath.Join(out, f+".args")); !strings.Contains(s, flags) {
						t.Errorf("%s argv %q lacks %q", f, s, flags)
					}
				}
			}},
		{name: "missing executable and nonzero exit", fakes: map[string]string{"claude": answer["claude"], "agy": fails}, args: all,
			rows: []string{"claude: ok", `codex: unavailable: exec: "codex": executable file not found`, "agy: unavailable: rate limited: try later"}},
		{name: "timeout kills the group, all unavailable", args: all[:4], code: 4, timeout: time.Second,
			fakes:  map[string]string{"claude": `"$SLEEP" 30 & echo $! > "$OUT/child.pid"; "$SLEEP" 30`, "codex": fails},
			rows:   []string{"claude: unavailable: timed out after 1s", "codex: unavailable: rate limited: try later"},
			stderr: []string{"all reviewers unavailable"}, check: childGone},
		{name: "a child left by a reviewer that exits is killed, its answer kept", args: one, rows: []string{"claude: ok"},
			fakes: map[string]string{"claude": `"$SLEEP" 30 & echo $! > "$OUT/child.pid"; echo NO_FINDINGS`}, check: childGone},
		{name: "duplicate reviewer", args: append(one, one...), code: 2, stderr: []string{"duplicate"}},
		{name: "over the limit", fakes: map[string]string{"claude": `: > "$OUT/started"; echo NO_FINDINGS`}, args: one, code: 2, max: 10,
			stderr: []string{"(limit 10)", "a.go: ", "a_test.go: "}, check: func(t *testing.T, out, _ string) {
				if _, err := os.Stat(filepath.Join(out, "started")); !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("the reviewer was started (%v)", err)
				}
			}},
		{name: "origin changed", fakes: map[string]string{"claude": `echo x > "$REPO/stray.txt"; echo NO_FINDINGS`}, args: one, code: 4,
			stderr: []string{"changed the original repository"}},
		{name: "read-only snapshot", args: one, rows: []string{"claude: ok"}, report: []string{"## claude\n\nREAD_ONLY\n"},
			fakes: map[string]string{"claude": `if [ -e .git ] || ! [ -f a_test.go ]; then echo NOT_A_SNAPSHOT
				elif echo x > new.txt || echo x > a.go || echo x > .assay-harness/PACKET.md; then echo WROTE; else echo READ_ONLY; fi`}},
		{name: "reviewers from the config, dirty warning", fakes: answer, config: `{"reviewers": ["agy", "claude"]}`,
			rows: []string{"agy: ok", "claude: ok"}, stderr: []string{"uncommitted changes"}},
		{name: "no reviewer", code: 2, stderr: []string{"no reviewers"}},
		{name: "unknown config key", config: `{"verify": ["true"]}`, code: 2, stderr: []string{"unknown field"}},
		{name: "broken config", config: `{"reviewers": `, code: 2, stderr: []string{".assay-harness.json"}},
		{name: "config with a second object", config: `{"reviewers": ["claude"]} {"x": 1}`, code: 2, stderr: []string{"after the configuration"}},
		{name: "config with a trailing brace", config: `{"reviewers": ["claude"]}}`, code: 2, stderr: []string{"after the configuration"}},
		{name: "unknown reviewer", args: []string{"--reviewer", "gpt"}, code: 2, stderr: []string{`"gpt"`}},
		{name: "unknown base", args: append([]string{"--base", "nosuch"}, one...), code: 3, stderr: []string{`"nosuch"`}},
		{name: "extra argument", args: append(one, "HEAD"), code: 2, stderr: []string{"usage: assay-harness review"}},
		{name: "-h is not a pass", args: []string{"-h"}, code: 2, stderr: []string{"-reviewer"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo, out, bin := newRepo(t), t.TempDir(), t.TempDir()
			head, base := git(t, "-C", repo, "rev-parse", "HEAD"), git(t, "-C", repo, "rev-parse", "main")
			path := filepath.Join(repo, ".assay-harness", "reviews", git(t, "-C", repo, "rev-parse", "HEAD^{tree}")[:12]+".md")
			for _, name := range []string{"git", "tar", "sh"} {
				if err := os.Symlink(tools[name], filepath.Join(bin, name)); err != nil {
					t.Fatal(err)
				}
			}
			for name, script := range tc.fakes {
				if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for k, v := range map[string]string{"PATH": bin, "OUT": out, "REPO": repo, "CAT": tools["cat"], "SLEEP": tools["sleep"]} {
				t.Setenv(k, v)
			}
			if tc.config != "" {
				write(t, filepath.Join(repo, ".assay-harness.json"), tc.config)
			}
			oldT, oldM := review.Timeout, review.MaxBytes
			review.Timeout, review.MaxBytes = cmp.Or(tc.timeout, 30*time.Second), cmp.Or(tc.max, oldM)
			t.Cleanup(func() { review.Timeout, review.MaxBytes = oldT, oldM })

			var stdout, stderr bytes.Buffer
			if code := run(append([]string{"review"}, tc.args...), &stdout, &stderr); code != tc.code {
				t.Errorf("code %d, want %d; stderr:\n%s", code, tc.code, stderr.String())
			}
			for _, s := range tc.stderr {
				if !strings.Contains(stderr.String(), s) {
					t.Errorf("stderr lacks %q:\n%s", s, stderr.String())
				}
			}
			b, err := os.ReadFile(path)
			report, lines := string(b), strings.Split(stdout.String(), "\n")
			if len(tc.rows) == 0 && (stdout.Len() > 0 || !errors.Is(err, fs.ErrNotExist)) {
				t.Errorf("want no report and no stdout; report: %v, stdout:\n%s", err, stdout.String())
			}
			if len(tc.rows) > 0 && (!strings.HasPrefix(report, "HEAD `"+head+"`\nbase `"+base+"`\npacket ") || lines[0] != path || len(lines) != len(tc.rows)+2) {
				t.Errorf("want %s with the head lines and %d rows on stdout; report (%v):\n%s\nstdout:\n%s", path, len(tc.rows), err, report, stdout.String())
			}
			for i, row := range tc.rows {
				name, status, _ := strings.Cut(row, ": ")
				if i+1 >= len(lines) || !strings.HasPrefix(lines[i+1], row) || !strings.Contains(report, "| "+name+" | "+status) {
					t.Errorf("row %q is not line %d of stdout and in the report:\n%s\n%s", row, i+2, stdout.String(), report)
				}
			}
			for _, s := range tc.report {
				if !strings.Contains(report, s) {
					t.Errorf("report lacks %q:\n%s", s, report)
				}
			}
			if tc.check != nil {
				tc.check(t, out, report)
			}
		})
	}
}
