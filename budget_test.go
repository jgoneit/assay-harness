package budget

import (
	"bytes"
	"encoding/json"
	"errors"
	"go/format"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jgoneit/assay-harness/internal/verify"
)

const (
	modulePath   = "github.com/jgoneit/assay-harness"
	maxProdLines = 3200
	maxTestLines = 3200
)

// docLimits are the line limits of the files an agent loads on every task; every other
// plugin/skills/*/SKILL.md is a specialized skill, loaded when picked, and gets toolLimit.
var docLimits = map[string]int{"AGENTS.md": 80, coreSkill: 80}

const (
	coreSkill = "plugin/skills/assay-harness/SKILL.md"
	toolLimit = 50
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
	t.Logf("prod=%d/%d test=%d/%d", prod, maxProdLines, test, maxTestLines)
	if prod == 0 || prod > maxProdLines {
		t.Errorf("prod Go lines = %d, want 1..%d", prod, maxProdLines)
	}
	if test > maxTestLines {
		t.Errorf("test Go lines = %d, want <= %d", test, maxTestLines)
	}
	skills, err := filepath.Glob("plugin/skills/*/SKILL.md")
	if err != nil || !slices.Contains(skills, coreSkill) {
		t.Fatalf("plugin/skills/*/SKILL.md = %v, %v; want it to list %s", skills, err, coreSkill)
	}
	paths := slices.Sorted(maps.Keys(docLimits))
	for _, p := range skills {
		if _, fixed := docLimits[p]; !fixed {
			paths = append(paths, p)
		}
	}
	for _, path := range paths {
		limit, ok := docLimits[path]
		if !ok {
			limit = toolLimit
		}
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		n := countLines(b)
		t.Logf("%s=%d/%d", path, n, limit)
		if n > limit {
			t.Errorf("%s lines = %d, want <= %d", path, n, limit)
		}
	}
}

func TestVersionParity(t *testing.T) {
	want := verify.Version
	for _, path := range []string{
		"plugin/plugin.json",
		"plugin/.claude-plugin/plugin.json",
		"plugin/.codex-plugin/plugin.json",
	} {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		var m struct {
			Version string `json:"version"`
		}
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		if m.Version != want {
			t.Errorf("%s version = %q, want %q", path, m.Version, want)
		}
	}
	b, err := os.ReadFile(".claude-plugin/marketplace.json")
	if err != nil {
		t.Fatalf("read marketplace.json: %v", err)
	}
	var mp struct {
		Metadata struct {
			Version string `json:"version"`
		} `json:"metadata"`
		Plugins []struct {
			Version string `json:"version"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(b, &mp); err != nil {
		t.Fatalf("parse marketplace.json: %v", err)
	}
	if mp.Metadata.Version != want || len(mp.Plugins) == 0 || mp.Plugins[0].Version != want {
		t.Errorf(".claude-plugin/marketplace.json versions = (%q, %+v), want %q", mp.Metadata.Version, mp.Plugins, want)
	}
}

func countLines(b []byte) int {
	n := bytes.Count(b, []byte{'\n'})
	if len(b) > 0 && b[len(b)-1] != '\n' {
		n++
	}
	return n
}
