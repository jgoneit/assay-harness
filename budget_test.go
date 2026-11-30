package budget

import (
	"bytes"
	"errors"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const (
	modulePath     = "github.com/jgoneit/assay-harness"
	maxProdLines   = 700 // Phase 1 limit; Phase 2 raises this to the 1,200 hard cap.
	maxTestLines   = 1500
	maxAgentsLines = 80
)

func TestBudget(t *testing.T) {
	out, err := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.go").Output()
	if err != nil {
		if ee, ok := errors.AsType[*exec.ExitError](err); ok && len(ee.Stderr) > 0 {
			t.Fatalf("git ls-files: %v: %s", err, bytes.TrimSpace(ee.Stderr))
		}
		t.Fatalf("git ls-files: %v", err)
	}
	var prod, test int
	seen := map[string]bool{}
	for path := range strings.SplitSeq(string(out), "\x00") {
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		content, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		formatted, err := format.Source(content)
		if err != nil {
			t.Errorf("%s: not gofmt-formatted: %v", path, err)
		} else if !bytes.Equal(formatted, content) {
			t.Errorf("%s: not gofmt-formatted", path)
		}
		if strings.HasSuffix(path, "_test.go") || strings.Contains("/"+path, "/testdata/") {
			test += countLines(content)
		} else {
			prod += countLines(content)
		}
	}
	mods, err := exec.Command("go", "list", "-m", "all").Output()
	if err != nil {
		if ee, ok := errors.AsType[*exec.ExitError](err); ok && len(ee.Stderr) > 0 {
			t.Fatalf("go list -m all: %v: %s", err, bytes.TrimSpace(ee.Stderr))
		}
		t.Fatalf("go list -m all: %v", err)
	}
	if got := strings.TrimSpace(string(mods)); got != modulePath {
		t.Errorf("go list -m all = %q, want %q", got, modulePath)
	}
	b, err := os.ReadFile("AGENTS.md")
	if err != nil {
		t.Fatal(err)
	}
	agents := countLines(b)
	t.Logf("prod=%d/%d test=%d/%d AGENTS.md=%d/%d", prod, maxProdLines, test, maxTestLines, agents, maxAgentsLines)
	if prod == 0 || prod > maxProdLines {
		t.Errorf("prod Go lines = %d, want 1..%d", prod, maxProdLines)
	}
	if test > maxTestLines {
		t.Errorf("test Go lines = %d, want <= %d", test, maxTestLines)
	}
	if agents > maxAgentsLines {
		t.Errorf("AGENTS.md lines = %d, want <= %d", agents, maxAgentsLines)
	}
}

func countLines(b []byte) int {
	n := bytes.Count(b, []byte{'\n'})
	if len(b) > 0 && b[len(b)-1] != '\n' {
		n++
	}
	return n
}
