package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jgoneit/assay-harness/internal/verify"
)

func TestRun(t *testing.T) {
	cases := []struct {
		name, outPrefix, errPrefix, errSubstr string
		args                                  []string
		wantCode                              int
	}{
		{name: "help", args: []string{"help"}, wantCode: 0, outPrefix: "usage: assay-harness"},
		{name: "-h", args: []string{"-h"}, wantCode: 0, outPrefix: "usage: assay-harness"},
		{name: "--help", args: []string{"--help"}, wantCode: 0, outPrefix: "usage: assay-harness"},
		{name: "version", args: []string{"version"}, wantCode: 0, outPrefix: "assay-harness v" + verify.Version},
		{name: "--version", args: []string{"--version"}, wantCode: 0, outPrefix: "assay-harness v" + verify.Version},
		{name: "-v", args: []string{"-v"}, wantCode: 0, outPrefix: "assay-harness v" + verify.Version},
		{name: "no args", wantCode: 2, errPrefix: "usage: assay-harness"},
		{name: "unknown", args: []string{"x"}, wantCode: 2, errSubstr: `unknown command "x"`},
		{name: "verify -h is not a pass", args: []string{"verify", "-h", "--", "true"}, wantCode: 2, errSubstr: "-base"},
		{name: "baseline -h is not a pass", args: []string{"baseline", "-h", "--", "true"}, wantCode: 2, errSubstr: "-worktree"},
		{name: "brief -h is not a pass", args: []string{"brief", "-h"}, wantCode: 2, errSubstr: "usage: assay-harness brief"},
		{name: "review import no args", args: []string{"review", "import"}, wantCode: 2, errSubstr: "usage: assay-harness review import"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			if got := run(tc.args, &out, &errBuf); got != tc.wantCode {
				t.Fatalf("code = %d, want %d (stderr %q)", got, tc.wantCode, errBuf.String())
			}
			if tc.outPrefix != "" && !strings.HasPrefix(out.String(), tc.outPrefix) {
				t.Errorf("stdout = %q, want prefix %q", out.String(), tc.outPrefix)
			}
			if tc.outPrefix == "" && out.Len() != 0 {
				t.Errorf("stdout = %q, want empty", out.String())
			}
			if tc.errPrefix != "" && !strings.HasPrefix(errBuf.String(), tc.errPrefix) {
				t.Errorf("stderr = %q, want prefix %q", errBuf.String(), tc.errPrefix)
			}
			if tc.errSubstr != "" && !strings.Contains(errBuf.String(), tc.errSubstr) {
				t.Errorf("stderr = %q, want substring %q", errBuf.String(), tc.errSubstr)
			}
			if tc.errPrefix == "" && tc.errSubstr == "" && errBuf.Len() != 0 {
				t.Errorf("stderr = %q, want empty", errBuf.String())
			}
		})
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "")
			os.Unsetenv(k)
		}
	}
	for k, v := range map[string]string{
		"HOME": dir, "XDG_CONFIG_HOME": dir, "GIT_CONFIG_GLOBAL": os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1", "GIT_ATTR_NOSYSTEM": "1", "GIT_AUTHOR_NAME": "T", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "T", "GIT_COMMITTER_EMAIL": "t@example.com",
		"ASSAY_HARNESS_POST_VERIFY_HOOK": "", "ASSAY_HARNESS_DIR": "", "ASSAY_HARNESS_LANG": "",
	} {
		t.Setenv(k, v)
	}
	repo := filepath.Join(dir, "repo")
	git(t, "init", "-q", "--template=", "-b", "main", repo)
	write(t, filepath.Join(repo, "a.go"), "package a\n")
	write(t, filepath.Join(repo, "sub", "ctx.md"), "CONTEXT-NOTE\n")
	git(t, "-C", repo, "add", ".")
	git(t, "-C", repo, "commit", "-qm", "base")
	git(t, "-C", repo, "switch", "-qc", "feat")
	write(t, filepath.Join(repo, "a.go"), "package a\n\nfunc A() {}\n")
	write(t, filepath.Join(repo, "a_test.go"), "package a\n")
	git(t, "-C", repo, "add", ".")
	git(t, "-C", repo, "commit", "-qm", "feature")
	t.Chdir(filepath.Join(repo, "sub"))
	return repo
}

func git(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := cmp.Or(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(content), 0o644)); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyBriefAndBaselineCLI(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo, ".git", "assay-harness", "brief.md"), "no block\n")

	var out, errOut bytes.Buffer
	if code := run([]string{"verify", "--", "true"}, &out, &errOut); code != 2 || strings.Contains(out.String(), "assay-harness:facts") {
		t.Errorf("brief without a block: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if err := os.Remove(filepath.Join(repo, ".git", "assay-harness", "brief.md")); err != nil {
		t.Fatal(err)
	}
	// Capture baseline at main via --worktree from sub/, then verify and refresh brief in English.
	if code := run([]string{"baseline", "--worktree", "--", "true"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "기준선") {
		t.Fatalf("baseline --worktree: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := run([]string{"verify", "--", "true"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "기준선 동치 통과") || !strings.Contains(out.String(), "`sub`: `true`") {
		t.Errorf("verify with baseline: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := run([]string{"brief", "--lang", "en"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "**Verified**") || !strings.Contains(out.String(), "baseline parity pass") {
		t.Errorf("brief --lang en: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
}

func TestBriefHookEmissionAndUnverifiedSuppression(t *testing.T) {
	repo, tmp := newRepo(t), t.TempDir()
	hook := filepath.Join(tmp, "hook")
	write(t, hook, "#!/bin/sh\ncat >\"$0.out\"\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ASSAY_HARNESS_POST_VERIFY_HOOK", hook)

	// Unverified commit: brief exits 1 and must NOT fire the post-verify hook.
	var out, errOut bytes.Buffer
	if code := run([]string{"brief"}, &out, &errOut); code != 1 {
		t.Fatalf("unverified brief code = %d, want 1", code)
	}
	if _, err := os.Stat(hook + ".out"); err == nil {
		t.Fatal("unverified brief unexpectedly fired post-verify hook")
	}

	// After verify passes and a fresh review report with disputed stats exists, brief fires hook with event="brief" and review_stats.
	out.Reset()
	if code := run([]string{"verify", "--", "true"}, &out, &errOut); code != 0 {
		t.Fatalf("verify code = %d, err %q", code, errOut.String())
	}
	tree := git(t, "-C", repo, "rev-parse", "HEAD^{tree}")
	base := git(t, "-C", repo, "rev-parse", "main")
	write(t, filepath.Join(repo, ".git", "assay-harness", "reviews", tree[:12]+".md"),
		"HEAD `h`\nbase `"+base+"`\npacket 10 bytes\nrounds 2 · fixed 3 · rejected 1 · deferred 0 · duplicate 0\n\n| reviewer | status |\n| --- | --- |\n| agy-claude | ok |\n")
	if err := os.Remove(hook + ".out"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := run([]string{"brief"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "리뷰 최신 (보류·기각 1건)") {
		t.Fatalf("brief after review: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	doc, err := os.ReadFile(hook + ".out")
	if err != nil {
		t.Fatalf("brief did not fire hook: %v", err)
	}
	var payload struct {
		Event, Result, Review string
		ExitCode              *int `json:"exit_code"`
		ReviewStats           struct {
			Rounds, Fixed, Rejected, Disputed int
		} `json:"review_stats"`
	}
	if err := json.Unmarshal(doc, &payload); err != nil || payload.Event != "brief" || payload.Result != "pass" ||
		payload.ExitCode == nil || *payload.ExitCode != 0 || payload.Review != "fresh" ||
		payload.ReviewStats.Rounds != 2 || payload.ReviewStats.Fixed != 3 || payload.ReviewStats.Disputed != 1 {
		t.Fatalf("brief hook payload = %s (parsed %+v, err %v)", doc, payload, err)
	}
}

func TestVerifyHook(t *testing.T) {
	repo, tmp := newRepo(t), t.TempDir()
	hook, slow := filepath.Join(tmp, "hook"), filepath.Join(tmp, "slow")
	write(t, hook, "#!/bin/sh\n{ pwd -P; cat; } >\"$0.out\"\nexit \"$HOOK_EXIT\"\n")
	write(t, slow, "#!/bin/sh\nexec sleep 10\n")
	if err := cmp.Or(os.Chmod(hook, 0o755), os.Chmod(slow, 0o755)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { verify.HookTimeout = 5 * time.Second })
	for _, tc := range []struct {
		path, exit, cmd, stderr string
		code                    int
	}{
		{hook, "0", "true", "", 0},
		{hook, "3", "false", "exit status 3", 1},
		{"hook", "0", "true", "not an absolute path", 0},
		{slow, "0", "true", "signal: killed", 0},
		{hook, "0", "touch new.txt", "changed the repository", 4},
		{hook, "0", "true", "uncommitted changes", 3},
	} {
		verify.HookTimeout = map[bool]time.Duration{true: 300 * time.Millisecond, false: 5 * time.Second}[tc.path == slow]
		t.Setenv("ASSAY_HARNESS_POST_VERIFY_HOOK", tc.path)
		t.Setenv("HOOK_EXIT", tc.exit)
		var out, errOut bytes.Buffer
		code := run(append([]string{"verify", "--"}, strings.Fields(tc.cmd)...), &out, &errOut)
		if code != tc.code || strings.Contains(out.String(), "-->") != (tc.code < 2) || !strings.Contains(errOut.String(), tc.stderr) || (tc.stderr == "") != (errOut.Len() == 0) {
			t.Errorf("%s exit %s: code %d, stdout %q, stderr %q", tc.path, tc.exit, code, out.String(), errOut.String())
		}
		got, err := os.ReadFile(hook + ".out")
		dir, doc, _ := strings.Cut(string(got), "\n")
		var facts struct {
			Version, Head, Result, Review, Cwd, Baseline string
			ExitCode                                     *int `json:"exit_code"`
			Tests, Other                                 struct{ New, Files, Added int }
		}
		n := map[bool]int{true: 1}[tc.code != 3]
		if want := map[int]string{0: "pass", 1: "fail", 3: "refused", 4: "changed"}[tc.code]; tc.path == hook && (err != nil || dir != repo ||
			json.Unmarshal([]byte(doc), &facts) != nil || facts.Version != verify.Version || facts.Cwd != "sub" ||
			facts.Head != git(t, "-C", repo, "rev-parse", "HEAD") || facts.Result != want || (facts.ExitCode == nil) != (n == 0) ||
			facts.Review != map[bool]string{true: "none"}[tc.code < 2] || facts.Tests.New != n || facts.Other.Files != n || facts.Other.Added != 2*n) {
			t.Errorf("hook read %q (%v)", got, err)
		}
	}
}
