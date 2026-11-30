package main

import (
	"bytes"
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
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
		{name: "no args", wantCode: 2, errPrefix: "usage: assay-harness"},
		{name: "unknown", args: []string{"x"}, wantCode: 2, errSubstr: `unknown command "x"`},
		{name: "verify -h is not a pass", args: []string{"verify", "-h", "--", "true"}, wantCode: 2, errSubstr: "-base"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			if got := run(tc.args, &out, &errBuf); got != tc.wantCode {
				t.Fatalf("code = %d, want %d", got, tc.wantCode)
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

// newRepo makes a repository that shares nothing with the machine (no user, global or system Git
// files; HOME in a temporary folder): a.go on main, then a feature commit on feat that changes it
// and adds a_test.go. It changes into .assay-harness/sub, which Git status does not count and
// which holds ctx.md.
func newRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir()) // git prints the top with symbolic links resolved
	if err != nil {
		t.Fatal(err)
	}
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "")
			os.Unsetenv(k)
		}
	}
	for k, v := range map[string]string{"HOME": dir, "XDG_CONFIG_HOME": dir, "GIT_CONFIG_GLOBAL": os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1", "GIT_ATTR_NOSYSTEM": "1", "GIT_AUTHOR_NAME": "T", "GIT_AUTHOR_EMAIL": "t@example.com",
		"GIT_COMMITTER_NAME": "T", "GIT_COMMITTER_EMAIL": "t@example.com"} {
		t.Setenv(k, v)
	}
	repo := filepath.Join(dir, "repo")
	git(t, "init", "-q", "--template=", "-b", "main", repo)
	write(t, filepath.Join(repo, "a.go"), "package a\n")
	git(t, "-C", repo, "add", ".")
	git(t, "-C", repo, "commit", "-qm", "base")
	git(t, "-C", repo, "switch", "-qc", "feat")
	write(t, filepath.Join(repo, "a.go"), "package a\n\nfunc A() {}\n")
	write(t, filepath.Join(repo, "a_test.go"), "package a\n")
	git(t, "-C", repo, "add", ".")
	git(t, "-C", repo, "commit", "-qm", "feature")
	write(t, filepath.Join(repo, ".assay-harness", "sub", "ctx.md"), "CONTEXT-NOTE\n")
	t.Chdir(filepath.Join(repo, ".assay-harness", "sub"))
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

// TestVerifyBrief runs verify from a subfolder of an isolated repository: a brief whose facts
// block cannot be written is exit 2 with no facts printed, and a missing brief is created at the
// repository top.
func TestVerifyBrief(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo, ".assay-harness", "brief.md"), "no block\n")

	var out, errOut bytes.Buffer
	if code := run([]string{"verify", "--", "true"}, &out, &errOut); code != 2 || strings.Contains(out.String(), "assay-harness:facts") {
		t.Errorf("brief without a block: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	out.Reset()
	if err := os.Remove(filepath.Join(repo, ".assay-harness", "brief.md")); err != nil {
		t.Fatal(err)
	}
	if code := run([]string{"verify", "--", "true"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "<!-- assay-harness:facts -->") {
		t.Errorf("new brief: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(repo, ".assay-harness", "brief.md")); err != nil {
		t.Errorf("the brief was not written at the repository top: %v", err)
	}
}
