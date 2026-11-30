package budget

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	maxProdLines   = 1200
	maxTestLines   = 1500
	maxAgentsLines = 80
)

func TestBudget(t *testing.T) {
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	var prod, test int
	if err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && path != "." && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.go") || slices.Contains(strings.Split(filepath.ToSlash(path), "/"), "testdata") {
			test += countLines(read(path))
		} else {
			prod += countLines(read(path))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(read("go.mod"), "\n") {
		if s := strings.TrimSpace(line); strings.HasPrefix(s, "require") {
			t.Errorf("go.mod has forbidden dependency: %s", s)
		}
	}
	agents := countLines(read("AGENTS.md"))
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

func countLines(s string) int {
	n := strings.Count(s, "\n")
	if len(s) > 0 && s[len(s)-1] != '\n' {
		n++
	}
	return n
}
