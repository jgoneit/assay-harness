package baseline

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestExtractFailures(t *testing.T) {
	out := "\x1b[31m--- FAIL: TestOrderSort (0.01s)\x1b[0m\n" +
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
	if d := Compare(nil, true, 0, nil); d.Status != "none" {
		t.Fatalf("nil baseline = %+v", d)
	}
	if d := Compare(&Record{Pass: true}, true, 0, nil); d.Status != "parity_pass" {
		t.Fatalf("parity_pass = %+v", d)
	}
	if d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestA"}}, true, 0, nil); d.Status != "fixed" || !slices.Equal(d.Fixed, []string{"TestA"}) {
		t.Fatalf("fixed = %+v", d)
	}
	if d := Compare(&Record{Pass: true}, false, 1, []string{"TestNew"}); d.Status != "regressed" || !slices.Equal(d.New, []string{"TestNew"}) {
		t.Fatalf("pass->fail = %+v", d)
	}
	d := Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1", "TestOld2"}}, false, 1, []string{"TestOld1"})
	if d.Status != "unchanged_fail" || !slices.Equal(d.Kept, []string{"TestOld1"}) || !slices.Equal(d.Fixed, []string{"TestOld2"}) || len(d.New) != 0 {
		t.Fatalf("unchanged_fail = %+v", d)
	}
	d = Compare(&Record{Pass: false, ExitCode: 1, Failures: []string{"TestOld1"}}, false, 1, []string{"TestOld1", "TestReg"})
	if d.Status != "regressed" || !slices.Equal(d.New, []string{"TestReg"}) {
		t.Fatalf("regressed = %+v", d)
	}
	// Never claim unchanged_fail when no failure tokens were parsed.
	if d := Compare(&Record{Pass: false, ExitCode: 1}, false, 1, nil); d.Status != "unparsed_fail" {
		t.Fatalf("unparsed_fail = %+v", d)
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
