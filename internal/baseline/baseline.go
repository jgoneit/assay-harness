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
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// MaxCaptureBytes caps per-stream in-memory output captured for failure token extraction.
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
	Truncated  bool     `json:"truncated,omitempty"`
	Aborted    bool     `json:"aborted,omitempty"`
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

// NewCapture creates a deterministic output collector with independent stdout and stderr streams.
func NewCapture() *Collector {
	return &Collector{
		stdout: streamCapture{hash: sha256.New()},
		stderr: streamCapture{hash: sha256.New()},
	}
}

type streamCapture struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	truncated bool
	hash      hash.Hash
}

func (s *streamCapture) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, _ = s.hash.Write(p)
	rem := MaxCaptureBytes - s.buf.Len()
	if rem >= len(p) {
		s.buf.Write(p)
	} else {
		if rem > 0 {
			s.buf.Write(p[:rem])
		}
		s.truncated = true
	}
	return len(p), nil
}

func (s *streamCapture) snapshot() ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]byte(nil), s.buf.Bytes()...), s.truncated
}

func (s *streamCapture) sum() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hash.Sum(nil)
}

// Collector receives stdout and stderr independently so concurrent writes cannot interleave
// or split failure lines across streams.
type Collector struct {
	stdout streamCapture
	stderr streamCapture
}

// StdoutWriter returns the writer for command stdout.
func (c *Collector) StdoutWriter() io.Writer { return &c.stdout }

// StderrWriter returns the writer for command stderr.
func (c *Collector) StderrWriter() io.Writer { return &c.stderr }

// Truncated reports whether either stream exceeded MaxCaptureBytes.
func (c *Collector) Truncated() bool {
	_, t1 := c.stdout.snapshot()
	_, t2 := c.stderr.snapshot()
	return t1 || t2
}

// Aborted reports whether either stream contains an unattributed runner-level panic/timeout/fatal abort.
func (c *Collector) Aborted() bool {
	outBytes, _ := c.stdout.snapshot()
	errBytes, _ := c.stderr.snapshot()
	return HasAbort(outBytes) || HasAbort(errBytes)
}

// Failures returns sorted, deduplicated failure identifiers parsed independently from stdout and stderr.
func (c *Collector) Failures() []string {
	outBytes, _ := c.stdout.snapshot()
	errBytes, _ := c.stderr.snapshot()
	seen := map[string]struct{}{}
	for _, f := range ExtractFailures(outBytes) {
		seen[f] = struct{}{}
	}
	for _, f := range ExtractFailures(errBytes) {
		seen[f] = struct{}{}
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

// SHA256 returns a deterministic hex digest combining stdout and stderr digests independently
// of write interleaving order.
func (c *Collector) SHA256() string {
	h := sha256.New()
	_, _ = h.Write(c.stdout.sum())
	_, _ = h.Write(c.stderr.sum())
	return hex.EncodeToString(h.Sum(nil))
}

var (
	ansiPattern  = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)
	goFail       = regexp.MustCompile(`^--- FAIL:\s+(\S+)`)
	goPkgFail    = regexp.MustCompile(`^FAIL\t(\S+)`)
	pytestFail   = regexp.MustCompile(`^(?:FAILED|ERROR)\s+(\S+)`)
	jestFail     = regexp.MustCompile(`^\s*FAIL +(\S+)`)
	cargoFail    = regexp.MustCompile(`^test\s+(\S+)\s+\.\.\.\s+FAILED$`)
	gradleFail   = regexp.MustCompile(`^(\S+\s+>\s+\S+)\s+FAILED$`)
	mavenFail    = regexp.MustCompile(`^\[ERROR\]\s+(\S+.*?)\s+Time elapsed:.*<<<\s*(?:FAILURE|ERROR)!`)
	nodeTestFail = regexp.MustCompile(`^\s*✖\s+(.+?)\s+\([0-9.]+m?s\)$`)
	abortPattern = regexp.MustCompile(`^(?:panic:|fatal error:|FATAL ERROR:|SIG(?:QUIT|ABRT|SEGV|KILL):|signal:\s+|WARNING: DATA RACE|Found [0-9]+ data race\(s\)|exit status [0-9]+)`)
)

// HasAbort reports whether command output contains a runner-level panic, timeout, race,
// signal/exit abort, or a Go package failure line not preceded by normal testing.M FAIL.
func HasAbort(output []byte) bool {
	clean := ansiPattern.ReplaceAllString(string(output), "")
	prev := ""
	for _, raw := range strings.Split(clean, "\n") {
		line := strings.TrimRight(raw, "\r")
		if abortPattern.MatchString(line) {
			return true
		}
		if goPkgFail.MatchString(line) && prev != "FAIL" {
			return true
		}
		trimmed := strings.TrimSpace(line)
		if trimmed != "" && !strings.HasPrefix(trimmed, "coverage:") {
			prev = trimmed
		}
	}
	return false
}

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
		goFail, goPkgFail, pytestFail, jestFail, cargoFail, gradleFail, mavenFail, nodeTestFail,
	} {
		if m := re.FindStringSubmatch(line); m != nil {
			return strings.TrimSpace(m[1])
		}
	}
	return ""
}

// Compare computes the deterministic regression delta between a base record and a HEAD run.
// When both fail without structured failure IDs, or when exit codes differ, a signal killed
// the run, output was truncated past MaxCaptureBytes, or a runner-level abort occurred,
// Status is "unparsed_fail" rather than falsely asserting zero regressions.
func Compare(rec *Record, headPass bool, headExit int, headFailures []string, headIncomplete bool) Delta {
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
	case headExit < 0 || rec.ExitCode != headExit || rec.Truncated || rec.Aborted || headIncomplete:
		d.Status = "unparsed_fail"
	case len(rec.Failures) > 0 && len(headFailures) > 0:
		d.Status = "unchanged_fail"
	default:
		d.Status = "unparsed_fail"
	}
	return d
}
