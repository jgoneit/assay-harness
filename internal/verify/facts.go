package verify

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jgoneit/assay-harness/internal/baseline"
	"github.com/jgoneit/assay-harness/internal/gitx"
	"github.com/jgoneit/assay-harness/internal/markdown"
)

//go:embed brief.md
var briefTemplateKo string

//go:embed brief.en.md
var briefTemplateEn string

const (
	openMark  = "<!-- assay-harness:facts -->"
	closeMark = "<!-- /assay-harness:facts -->"
)

// Refs summarizes line citations and changed-file coverage outside the facts block.
type Refs struct {
	Total, OK   int
	Unmentioned []string
	Digest      string
}

// Brief rewrites the Korean facts block of the brief at path.
func Brief(path string, r Result) (Refs, error) { return BriefLang(path, r, "ko") }

// BriefLang rewrites the facts block at path in lang ("ko" or "en"), creating from template when missing.
func BriefLang(path string, r Result, lang string) (Refs, error) {
	tmpl := briefTemplateKo
	if lang == "en" {
		tmpl = briefTemplateEn
	}
	text, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		text, err = []byte(tmpl), nil
	}
	if err != nil {
		return Refs{}, err
	}
	before, rest, opened := strings.Cut(string(text), openMark)
	_, after, closed := strings.Cut(rest, closeMark)
	if !opened || !closed {
		return Refs{}, fmt.Errorf("%s has no facts block (%s ... %s)", path, openMark, closeMark)
	}
	refs := checkRefs(r, before+after)
	return refs, WriteFile(path, []byte(before+FactsLang(r, refs, lang)+after))
}

// WriteFile replaces path atomically through a temporary file and rename.
func WriteFile(path string, b []byte) error {
	tmp := fmt.Sprintf("%s.%d.tmp", path, os.Getpid())
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err == nil {
		if err = os.WriteFile(tmp, b, 0o644); err == nil {
			return os.Rename(tmp, path)
		}
	}
	return errors.Join(err, os.Remove(tmp))
}

func checkRefs(r Result, body string) Refs {
	spans := markdown.CodeSpans(body)
	refs := Refs{Digest: markdown.Digest(body)}
	lineCache := map[string]int{}
	for _, s := range spans {
		ref, ok := markdown.ParseRef(s)
		if !ok {
			continue
		}
		refs.Total++
		lines, cached := lineCache[ref.Path]
		if !cached {
			blob, err := gitx.Run(r.Root, "cat-file", "blob", r.Head+":"+ref.Path)
			if err != nil {
				lines = -1
			} else {
				lines = strings.Count(string(blob), "\n")
				if len(blob) > 0 && blob[len(blob)-1] != '\n' {
					lines++
				}
			}
			lineCache[ref.Path] = lines
		}
		if lines >= 0 && 1 <= ref.Start && ref.Start <= ref.End && ref.End <= lines {
			refs.OK++
		}
	}
	for _, p := range r.Other.Paths {
		if !markdown.MentionsPath(spans, p) {
			refs.Unmentioned = append(refs.Unmentioned, p)
		}
	}
	return refs
}

// Facts renders the Korean facts block.
func Facts(r Result, refs Refs) string { return FactsLang(r, refs, "ko") }

type localeLabels struct {
	hdrFmt, passWord, failWord, unverified, secUnit     string
	shrunkPrefix, foldSummary, cwdPrefix, notRunCmd     string
	parityPass, fixedN, fixedPlain, unchangedFail       string
	unparsedFail, regressedN, regressedPlain, reviewMap string
}

var locales = map[string]localeLabels{
	"ko": {
		hdrFmt:   "**자동 확인** `%.7s` (변경 전 `%.7s`) · %s%s · 테스트 외 %d파일 +%d/-%d · 테스트 추가 %d · 수정 %d%s · 삭제 %d%s · 가리킨 줄 %d/%d 있음 · 브리프에 없는 변경 파일 %d%s · 리뷰 %s",
		passWord: "검증 **통과**", failWord: "검증 **실패**", unverified: "검증 **미실행**", secUnit: "초",
		shrunkPrefix: " (줄어듦 ", foldSummary: "검증 명령과 테스트 파일", cwdPrefix: "경로 `%s` · ", notRunCmd: "(미실행)",
		parityPass: "기준선 동치 통과", fixedN: "기준선 실패 %d건 해결", fixedPlain: "기준선 실패 해결",
		unchangedFail: "기준선 신규 회귀 0건 (기존 실패 %d건 유지)", unparsedFail: "기준선도 실패 (exit %d, 세부 항목 미식별)",
		regressedN: "기준선 신규 회귀 +%d건%s", regressedPlain: "기준선 대비 회귀",
	},
	"en": {
		hdrFmt:   "**Verified** `%.7s` (base `%.7s`) · %s%s · non-test %d files +%d/-%d · tests +%d new · ~%d changed%s · -%d deleted%s · cited lines %d/%d valid · unmentioned files %d%s · review %s",
		passWord: "check **PASS**", failWord: "check **FAIL**", unverified: "check **UNVERIFIED**", secUnit: "s",
		shrunkPrefix: " (shrunk ", foldSummary: "Verification command and test files", cwdPrefix: "cwd `%s` · ", notRunCmd: "(not run)",
		parityPass: "baseline parity pass", fixedN: "baseline fixed %d", fixedPlain: "baseline failure fixed",
		unchangedFail: "baseline 0 new regressions (%d pre-existing)", unparsedFail: "baseline also failed (exit %d, unparsed)",
		regressedN: "baseline +%d regressions%s", regressedPlain: "baseline regression",
	},
}

// FactsLang renders the facts block in Korean ("ko") or English ("en").
func FactsLang(r Result, refs Refs, lang string) string {
	loc, ok := locales[lang]
	if !ok {
		lang, loc = "ko", locales["ko"]
	}
	checkPart := loc.unverified
	if !r.Unverified {
		word := loc.failWord
		if r.Pass {
			word = loc.passWord
		}
		checkPart = fmt.Sprintf("%s (%s, %.1f%s)", word, shortCmd(r.RelDir, r.Command), r.Duration.Seconds(), loc.secUnit)
	}
	basePart := baselineSummary(r.Baseline, loc)
	if basePart != "" {
		basePart = " · " + basePart
	}
	rev := r.Review
	if lang == "en" {
		rev = map[string]string{"최신": "fresh", "낡음": "stale", "없음": "none"}[r.Review]
		if rev == "" {
			rev = "none"
		}
	}
	if r.Review == "최신" {
		if d := r.ReviewStats.Disputed(); d > 0 {
			if lang == "en" {
				rev = fmt.Sprintf("fresh (%d disputed)", d)
			} else {
				rev = fmt.Sprintf("최신 (보류·기각 %d건)", d)
			}
		}
	}
	fullCmd := loc.notRunCmd
	if !r.Unverified && len(r.Command) > 0 {
		fullCmd = "`" + inline(strings.Join(r.Command, " ")) + "`"
	}
	cwdPart := ""
	if r.RelDir != "" && r.RelDir != "." {
		cwdPart = fmt.Sprintf(loc.cwdPrefix, inline(r.RelDir))
	}
	detailFmt := "%s%s · 테스트 추가 %s · 수정 %s%s · 삭제 %s"
	if lang == "en" {
		detailFmt = "%s%s · new %s · changed %s%s · deleted %s"
	}
	headLine := fmt.Sprintf(loc.hdrFmt,
		r.Head, r.Base, checkPart, basePart, len(r.Other.Paths), r.Other.Added, r.Other.Deleted,
		len(r.NewTests.Paths), len(r.ChangedTests.Paths), strings.Replace(quote(r.ChangedTests.Shrunk), " (", loc.shrunkPrefix, 1),
		len(r.DeletedTests.Paths), quote(r.DeletedTests.Paths),
		refs.OK, refs.Total, len(refs.Unmentioned), quote(refs.Unmentioned), rev)
	detailLine := fmt.Sprintf(detailFmt, cwdPart, fullCmd, r.NewTests, r.ChangedTests, quote(r.ChangedTests.Paths), r.DeletedTests)
	return fmt.Sprintf("%s\n%s\n<details><summary>%s</summary>\n\n%s\n</details>\n%s",
		openMark, headLine, loc.foldSummary, detailLine, closeMark)
}

func baselineSummary(d baseline.Delta, loc localeLabels) string {
	switch d.Status {
	case "parity_pass":
		return loc.parityPass
	case "fixed":
		if len(d.Fixed) > 0 {
			return fmt.Sprintf(loc.fixedN, len(d.Fixed))
		}
		return loc.fixedPlain
	case "unchanged_fail":
		return fmt.Sprintf(loc.unchangedFail, len(d.Kept))
	case "unparsed_fail":
		return fmt.Sprintf(loc.unparsedFail, d.BaseExit)
	case "regressed":
		if len(d.New) > 0 {
			return fmt.Sprintf(loc.regressedN, len(d.New), quote(d.New[:min(len(d.New), 3)]))
		}
		return loc.regressedPlain
	default:
		return ""
	}
}

func shortCmd(relDir string, cmd []string) string {
	full := inline(strings.Join(cmd, " "))
	if runes := []rune(full); len(runes) > 64 {
		full = string(runes[:63]) + "…"
	}
	if relDir != "" && relDir != "." {
		return fmt.Sprintf("`%s`: `%s`", inline(relDir), full)
	}
	return fmt.Sprintf("`%s`", full)
}

// ReviewState returns "최신" when tree's report matches base with an ok row, "낡음", or "없음".
func ReviewState(private, tree, base string) string {
	st, _ := ReviewDetails(private, tree, base)
	return st
}

// ParseReviewStats parses an imported rounds stats line from a review report header.
func ParseReviewStats(head string) (ReviewStats, bool) {
	for line := range strings.SplitSeq(head, "\n") {
		if strings.HasPrefix(line, "rounds ") {
			var s ReviewStats
			if n, err := fmt.Sscanf(line, "rounds %d · fixed %d · rejected %d · deferred %d · duplicate %d",
				&s.Rounds, &s.Fixed, &s.Rejected, &s.Deferred, &s.Duplicate); err == nil && n == 5 &&
				s.Rounds >= 0 && s.Fixed >= 0 && s.Rejected >= 0 && s.Deferred >= 0 && s.Duplicate >= 0 {
				return s, true
			}
			break
		}
	}
	return ReviewStats{}, false
}

// ReviewDetails returns the review freshness state and parsed imported round stats when fresh.
func ReviewDetails(private, tree, base string) (string, ReviewStats) {
	dir := filepath.Join(private, "reviews")
	b, err := os.ReadFile(filepath.Join(dir, tree[:min(len(tree), 12)]+".md"))
	table, _, _ := strings.Cut(string(b), "\n\n## ")
	head, _, _ := strings.Cut(table, "\n\n")
	if err == nil && strings.Contains(head+"\n", "\nbase `"+base+"`\n") && strings.Contains(table, " | ok |") {
		st, _ := ParseReviewStats(head)
		return "최신", st
	}
	if es, _ := os.ReadDir(dir); slices.ContainsFunc(es, func(e os.DirEntry) bool { return strings.HasSuffix(e.Name(), ".md") }) {
		return "낡음", ReviewStats{}
	}
	return "없음", ReviewStats{}
}

func inline(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)
	return strings.ReplaceAll(s, closeMark, "<!-- /assay-harness facts -->")
}

func quote(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	return " (`" + inline(strings.Join(paths, "`, `")) + "`)"
}
