// Package baseline captures deterministic base-commit check runs and compares them
// against HEAD runs to separate pre-existing failures from newly introduced regressions.
package baseline

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// MaxCaptureBytes caps in-memory output captured for failure token extraction.
const MaxCaptureBytes = 4 << 20

// Record is one persisted baseline run for (Base, RelDir, Command).
type Record struct {
	Base       string   `json:"base"`
	RelDir     string   `json:"cwd"`
	Command    []string `json:"command"`
	Pass       bool     `json:"pass"`
	ExitCode   int      `json:"exit_code"`
	DurationMS int64    `json:"duration_ms"`
	Failures   []string `json:"failures"`
	OutputHash string   `json:"output_sha256,omitempty"`
}

// Delta is the deterministic comparison between a recorded base run and a HEAD run.
type Delta struct {
	Status   string   `json:"status"` // none | parity_pass | fixed | unchanged_fail | unparsed_fail | regressed
	BasePass bool     `json:"base_pass,omitempty"`
	BaseExit int      `json:"base_exit,omitempty"`
	Kept     []string `json:"kept,omitempty"`
	New      []string `json:"new,omitempty"`
	Fixed    []string `json:"fixed,omitempty"`
}

// Key returns the deterministic storage key for a (base, relDir, cmd) tuple.
func Key(base, relDir string, cmd []string) string {
	h := sha256.New()
	_, _ = io.WriteString(h, base+"\x00"+relDir+"\x00")
	for _, arg := range cmd {
		_, _ = io.WriteString(h, arg+"\x00")
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Path returns the JSON path for a baseline record under private.
func Path(private, base, relDir string, cmd []string) string {
	return filepath.Join(private, "baselines", Key(base, relDir, cmd)+".json")
}

// Load reads a baseline record if present. A missing file returns (nil, nil).
func Load(path string) (*Record, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var rec Record
	if err := json.Unmarshal(b, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

// Save writes rec deterministically to path using a temp file and rename.
func Save(path string, rec Record) error {
	if rec.Failures == nil {
		rec.Failures = []string{}
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return errors.Join(err, os.Remove(tmp))
	}
	return nil
}

// NewCapture creates a concurrency-safe output collector paired with a SHA-256 hasher.
func NewCapture() *Collector {
	return &Collector{hash: sha256.New()}
}

// Collector receives stdout and stderr bytes concurrently from a command without unbounded memory growth.
type Collector struct {
	mu   sync.Mutex
	buf  bytes.Buffer
	hash interface {
		io.Writer
		Sum([]byte) []byte
	}
}

func (c *Collector) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, _ = c.hash.Write(p)
	if rem := MaxCaptureBytes - c.buf.Len(); rem > 0 {
		if len(p) > rem {
			c.buf.Write(p[:rem])
		} else {
			c.buf.Write(p)
		}
	}
	return len(p), nil
}

// Failures returns sorted, deduplicated failure identifiers parsed from collected output.
func (c *Collector) Failures() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return ExtractFailures(c.buf.Bytes())
}

// SHA256 returns the hex SHA-256 digest of all observed output bytes.
func (c *Collector) SHA256() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return hex.EncodeToString(c.hash.Sum(nil))
}

var (
	ansiPattern  = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	goFail       = regexp.MustCompile(`^--- FAIL:\s+(\S+)`)
	goBuildFail  = regexp.MustCompile(`^FAIL\t(\S+)\s+\[(build|setup) failed\]`)
	pytestFail   = regexp.MustCompile(`^(?:FAILED|ERROR)\s+(\S+)`)
	jestFail     = regexp.MustCompile(`^\s*FAIL\s+(\S+)`)
	cargoFail    = regexp.MustCompile(`^test\s+(\S+)\s+\.\.\.\s+FAILED$`)
	gradleFail   = regexp.MustCompile(`^(\S+\s+>\s+\S+)\s+FAILED$`)
	mavenFail    = regexp.MustCompile(`^\[ERROR\]\s+(\S+.*?)\s+Time elapsed:.*<<<\s*(?:FAILURE|ERROR)!`)
	nodeTestFail = regexp.MustCompile(`^\s*✖\s+(.+?)\s+\([0-9.]+m?s\)$`)
)

// ExtractFailures parses well-known test-runner failure identifiers from command output.
func ExtractFailures(output []byte) []string {
	clean := ansiPattern.ReplaceAllString(string(output), "")
	seen := map[string]struct{}{}
	for _, raw := range strings.Split(clean, "\n") {
		line := strings.TrimRight(raw, "\r")
		if id := matchFailureLine(line); id != "" {
			seen[id] = struct{}{}
		}
	}
	if len(seen) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func matchFailureLine(line string) string {
	for _, re := range []*regexp.Regexp{
		goFail, goBuildFail, pytestFail, jestFail, cargoFail, gradleFail, mavenFail, nodeTestFail,
	} {
		if m := re.FindStringSubmatch(line); m != nil {
			return strings.TrimSpace(m[1])
		}
	}
	return ""
}

// Compare computes the deterministic regression delta between a base record and a HEAD run.
// When both fail without structured failure IDs, Status is "unparsed_fail" rather than
// falsely asserting zero regressions.
func Compare(rec *Record, headPass bool, headExit int, headFailures []string) Delta {
	if rec == nil {
		return Delta{Status: "none"}
	}
	d := Delta{BasePass: rec.Pass, BaseExit: rec.ExitCode}
	switch {
	case rec.Pass && headPass:
		d.Status = "parity_pass"
		return d
	case !rec.Pass && headPass:
		d.Status = "fixed"
		d.Fixed = append([]string(nil), rec.Failures...)
		return d
	case rec.Pass && !headPass:
		d.Status = "regressed"
		d.New = append([]string(nil), headFailures...)
		return d
	}
	baseSet := make(map[string]struct{}, len(rec.Failures))
	for _, f := range rec.Failures {
		baseSet[f] = struct{}{}
	}
	headSet := make(map[string]struct{}, len(headFailures))
	for _, f := range headFailures {
		headSet[f] = struct{}{}
		if _, ok := baseSet[f]; ok {
			d.Kept = append(d.Kept, f)
		} else {
			d.New = append(d.New, f)
		}
	}
	for _, f := range rec.Failures {
		if _, ok := headSet[f]; !ok {
			d.Fixed = append(d.Fixed, f)
		}
	}
	slices.Sort(d.Kept)
	slices.Sort(d.New)
	slices.Sort(d.Fixed)
	switch {
	case len(d.New) > 0:
		d.Status = "regressed"
	case len(rec.Failures) > 0 && len(headFailures) > 0:
		d.Status = "unchanged_fail"
	default:
		d.Status = "unparsed_fail"
	}
	return d
}
