package review

import "testing"

func TestFormatReport(t *testing.T) {
	rep := Report{
		Head: "1111111111111111111111111111111111111111", Base: "2222222222222222222222222222222222222222", PacketBytes: 42,
		Outcomes: []Outcome{
			{Reviewer: "codex", Status: "ok", Output: "finding 1\n\n"},
			{Reviewer: "claude", Status: "unavailable: err | a\nb\r\nc"},
			{Reviewer: "agy", Status: "ok", Output: "NO_FINDINGS"},
		},
	}
	want := "HEAD `1111111111111111111111111111111111111111`\n" +
		"base `2222222222222222222222222222222222222222`\n" +
		"packet 42 bytes\n\n" +
		"| reviewer | status |\n" +
		"| --- | --- |\n" +
		"| codex | ok |\n" +
		"| claude | unavailable: err / a b c |\n" +
		"| agy | ok |\n\n" +
		"## codex\n\nfinding 1\n\n" +
		"## claude\n\n(unavailable)\n\n" +
		"## agy\n\nNO_FINDINGS\n"
	got := string(formatReport(rep))
	if got != want {
		t.Fatalf("formatReport:\n%q\nwant:\n%q", got, want)
	}
	if again := string(formatReport(rep)); again != got {
		t.Fatalf("formatReport not deterministic")
	}
}
