package main

import (
	"bytes"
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

// TestVerifyBrief runs verify from a subfolder of an isolated repository: a relative --brief is
// resolved against the repository top, and a brief whose facts block cannot be written is exit
// 2 with no facts printed.
func TestVerifyBrief(t *testing.T) {
	dir := t.TempDir()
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
	for _, args := range [][]string{{"init", "-q", "--template=", "-b", "main", repo}, {"-C", repo, "commit", "-q", "--allow-empty", "-m", "base"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	if err := os.MkdirAll(filepath.Join(repo, ".assay-harness", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".assay-harness", "brief.md"), []byte("no block\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(repo, ".assay-harness", "sub"))

	var out, errOut bytes.Buffer
	if code := run([]string{"verify", "--", "true"}, &out, &errOut); code != 2 || strings.Contains(out.String(), "assay-harness:facts") {
		t.Errorf("brief without a block: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := run([]string{"verify", "--brief", ".assay-harness/notes.md", "--", "true"}, &out, &errOut); code != 0 ||
		!strings.Contains(out.String(), "<!-- assay-harness:facts -->") {
		t.Errorf("relative --brief: code %d, stdout %q, stderr %q", code, out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(repo, ".assay-harness", "notes.md")); err != nil {
		t.Errorf("the brief was not written at the repository top: %v", err)
	}
}
