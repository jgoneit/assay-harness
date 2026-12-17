package markdown

import (
	"slices"
	"strings"
	"testing"
)

func TestCodeSpansFencedAndMultiTick(t *testing.T) {
	body := strings.Join([]string{
		"Before `a.go:10` and `` b.go:2 ` literal ``.",
		"```sh",
		"error: cannot open `foo'",
		"`ignored.go:1`",
		"```",
		"~~~text",
		"`also_ignored.go:2`",
		"~~~",
		"After `c.go#L4-L9` and `d.go:3-5` and unmatched `dangling.",
	}, "\n")
	got := CodeSpans(body)
	want := []string{"a.go:10", "b.go:2 ` literal", "c.go#L4-L9", "d.go:3-5"}
	if !slices.Equal(got, want) {
		t.Fatalf("CodeSpans = %#v, want %#v", got, want)
	}
}

func TestParseRefAndMentionsPath(t *testing.T) {
	cases := []struct {
		span string
		ok   bool
		want Ref
	}{
		{"a.go:3", true, Ref{"a.go", 3, 3}},
		{"a.go:2-5", true, Ref{"a.go", 2, 5}},
		{"a.go#L7", true, Ref{"a.go", 7, 7}},
		{"a.go#L7-L12", true, Ref{"a.go", 7, 12}},
		{"a.go#L7-12", true, Ref{"a.go", 7, 12}},
		{"a.go:0", true, Ref{"a.go", 0, 0}},
		{"a.go:5-2", true, Ref{"a.go", 5, 2}},
		{"ratio 3:2", false, Ref{}},
		{"d d.go:1", false, Ref{}},
	}
	for _, tc := range cases {
		got, ok := ParseRef(tc.span)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("ParseRef(%q) = (%+v, %v), want (%+v, %v)", tc.span, got, ok, tc.want, tc.ok)
		}
	}
	spans := []string{"cmd/app/main.go", "pkg/a.go#L10-L20", "pkg/b.go:4", "old+main.go"}
	if !MentionsPath(spans, "cmd/app/main.go") || !MentionsPath(spans, "pkg/a.go") || !MentionsPath(spans, "pkg/b.go") {
		t.Error("MentionsPath missed valid mentions")
	}
	if MentionsPath(spans, "main.go") {
		t.Error("MentionsPath matched suffix of another path")
	}
}
