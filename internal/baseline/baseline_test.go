package baseline

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestExtractFailures(t *testing.T) {
	out := "\x1b[31m--- FAIL: TestOrderSort (0.01s)\x1b[0m\n" +
		"FAIL\tgithub.com/example/pkg\t0.01s\n" +
		"FAILED tests/test_mapper.py::test_null_param - AssertionError\n" +
		" FAIL src/order.test.ts\n" +
		"test parser::case_a ... FAILED\n" +
		"OrderTest > sortByColumn FAILED\n" +
		"  ✖ renders empty state (12.3ms)\n" +
		"--- FAIL: TestOrderSort (0.02s)\n"
	got := ExtractFailures([]byte(out))
	want := []string{
		"OrderTest > sortByColumn",
		"TestOrderSort",
		"github.com/example/pkg",
		"parser::case_a",
		"renders empty state",
		"src/order.test.ts",
		"tests/test_mapper.py::test_null_param",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("ExtractFailures =\n%#v\nwant\n%#v", got, want)
	}
}

func TestCompare(t *testing.T) {
	if d := Compare(nil, true, 0, nil, false); d.Status != "none" {
		t.Fatalf("nil baseline = %+v", d)
	}
	if d := Compare(&Record{Pass: true}, true, 0, nil, false); d.Status != "parity_pass" {
		t.Fatalf("parity_pass = %+v", d)
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestA"}}, true, 0, nil, false); d.Status != "fixed" || !slices.Equal(d.Fixed, []string{"TestA"}) {
		t.Fatalf("fixed = %+v", d)
	}
	if d := Compare(&Record{Pass: true}, false, 1, []string{"TestNew"}, false); d.Status != "regressed" || !slices.Equal(d.New, []string{"TestNew"}) {
		t.Fatalf("pass->fail = %+v", d)
	}
	d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1", "TestOld2"}}, false, 1, []string{"TestOld1"}, false)
	if d.Status != "unchanged_fail" || !slices.Equal(d.Kept, []string{"TestOld1"}) || !slices.Equal(d.Fixed, []string{"TestOld2"}) || len(d.New) != 0 {
		t.Fatalf("unchanged_fail = %+v", d)
	}
	d = Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1"}}, false, 1, []string{"TestOld1", "TestReg"}, false)
	if d.Status != "regressed" || !slices.Equal(d.New, []string{"TestReg"}) {
		t.Fatalf("regressed = %+v", d)
	}
	// Never claim unchanged_fail when no failure tokens were parsed, exit code changed, signal killed, or output truncated.
	if d := Compare(&Record{Pass: false, ExitCode: 1}, false, 1, nil, false); d.Status != "unparsed_fail" {
		t.Fatalf("unparsed_fail = %+v", d)
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1"}}, false, -1, []string{"TestOld1"}, false); d.Status != "unparsed_fail" {
		t.Fatalf("signal killed = %+v, want unparsed_fail", d)
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1"}}, false, 2, []string{"TestOld1"}, false); d.Status != "unparsed_fail" {
		t.Fatalf("exit mismatch = %+v, want unparsed_fail", d)
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1"}}, false, 1, []string{"TestOld1"}, true); d.Status != "unparsed_fail" {
		t.Fatalf("truncated head = %+v, want unparsed_fail", d)
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Truncated: true, Failures: []string{"TestOld1"}}, false, 1, []string{"TestOld1"}, false); d.Status != "unparsed_fail" {
		t.Fatalf("truncated base = %+v, want unparsed_fail", d)
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Aborted: true, Failures: []string{"TestOld1"}}, false, 1, []string{"TestOld1"}, false); d.Status != "unparsed_fail" {
		t.Fatalf("aborted base = %+v, want unparsed_fail", d)
	}
	cPanic := NewCapture()
	_, _ = cPanic.StdoutWriter().Write([]byte("--- FAIL: TestOld1 (0.01s)\npanic: test timed out after 10m0s\nFAIL\tex/a\t600.1s\n"))
	if !cPanic.Aborted() {
		t.Fatal("panic timeout output did not set Aborted=true")
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1", "ex/a"}}, false, 1, cPanic.Failures(), cPanic.Truncated() || cPanic.Aborted()); d.Status != "unparsed_fail" {
		t.Fatalf("panic timeout head = %+v, want unparsed_fail", d)
	}
	// Normal Go package failure (preceded by standalone FAIL, even with -cover) stays unchanged_fail.
	cNormal := NewCapture()
	_, _ = cNormal.StdoutWriter().Write([]byte("--- FAIL: TestOld1 (0.01s)\nFAIL\ncoverage: 50.0% of statements\nFAIL\tex/a\t0.01s\n"))
	if cNormal.Aborted() {
		t.Fatal("normal Go test failure with coverage falsely set Aborted=true")
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1", "ex/a"}}, false, 1, cNormal.Failures(), cNormal.Truncated() || cNormal.Aborted()); d.Status != "unchanged_fail" {
		t.Fatalf("normal Go fail = %+v, want unchanged_fail", d)
	}
	// Same-package os.Exit(1) omits standalone FAIL -> Aborted=true -> unparsed_fail.
	cExitSame := NewCapture()
	_, _ = cExitSame.StdoutWriter().Write([]byte("--- FAIL: TestOld1 (0.01s)\nFAIL\tex/a\t0.01s\n"))
	if !cExitSame.Aborted() {
		t.Fatal("same-package os.Exit(1) did not set Aborted=true")
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1", "ex/a"}}, false, 1, cExitSame.Failures(), cExitSame.Truncated() || cExitSame.Aborted()); d.Status != "unparsed_fail" {
		t.Fatalf("same-package os.Exit(1) = %+v, want unparsed_fail", d)
	}
	// Second package failing via TestMain/os.Exit(1) surfaces as New=["ex/b"] -> regressed.
	cOtherPkg := NewCapture()
	_, _ = cOtherPkg.StdoutWriter().Write([]byte("--- FAIL: TestOld1 (0.01s)\nFAIL\nFAIL\tex/a\t0.01s\nexit status 1\nFAIL\tex/b\t0.003s\n"))
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1", "ex/a"}}, false, 1, cOtherPkg.Failures(), cOtherPkg.Truncated() || cOtherPkg.Aborted()); d.Status != "regressed" || !slices.Equal(d.New, []string{"ex/b"}) {
		t.Fatalf("second-package TestMain exit = %+v, want regressed with New=[ex/b]", d)
	}
}

func TestCollectorStreamIsolationAndTruncation(t *testing.T) {
	// Different interleaving orders between stdout and stderr must produce identical SHA256 and Failures.
	c1, c2 := NewCapture(), NewCapture()
	_, _ = c1.StdoutWriter().Write([]byte("--- FAIL: "))
	_, _ = c1.StderrWriter().Write([]byte("warning: noisy stderr\n"))
	_, _ = c1.StdoutWriter().Write([]byte("TestSplitLine (0.01s)\n"))

	_, _ = c2.StderrWriter().Write([]byte("warning: noisy stderr\n"))
	_, _ = c2.StdoutWriter().Write([]byte("--- FAIL: TestSplitLine (0.01s)\n"))

	if c1.SHA256() != c2.SHA256() {
		t.Fatalf("interleaved SHA256 differed: %s != %s", c1.SHA256(), c2.SHA256())
	}
	if want := []string{"TestSplitLine"}; !slices.Equal(c1.Failures(), want) || !slices.Equal(c2.Failures(), want) {
		t.Fatalf("Failures = %v / %v, want %v", c1.Failures(), c2.Failures(), want)
	}
	if c1.Truncated() {
		t.Fatal("small capture reported Truncated=true")
	}
	big := make([]byte, MaxCaptureBytes+1)
	_, _ = c1.StdoutWriter().Write(big)
	if !c1.Truncated() {
		t.Fatal("oversized capture reported Truncated=false")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	p := Path(t.TempDir(), "aaaa", "packages/api", []string{"npm", "test"})
	rec := Record{Base: "aaaa", RelDir: "packages/api", Command: []string{"npm", "test"}, Pass: false, ExitCode: 1, Failures: []string{"TestA"}}
	if err := Save(p, rec); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p)
	if err != nil || got == nil || got.Base != rec.Base || got.RelDir != rec.RelDir || !slices.Equal(got.Failures, rec.Failures) {
		t.Fatalf("Load = %+v (%v)", got, err)
	}
	if missing, err := Load(filepath.Join(t.TempDir(), "nope.json")); err != nil || missing != nil {
		t.Fatalf("missing Load = %+v (%v)", missing, err)
	}
}
