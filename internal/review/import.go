package review

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jgoneit/assay-harness/internal/gitx"
	"github.com/jgoneit/assay-harness/internal/verify"
)

const cleanReviewSchema = "clean-review/round/v1"

// ImportOptions configures `assay-harness review import`.
type ImportOptions struct {
	Dir       string   // working directory inside the repository
	Base      string   // explicit base commit ("" uses verify.ResolveBase)
	RoundDirs []string // ordered clean-review round directories
}

type crRound struct {
	Schema             string                `json:"schema"`
	Round              string                `json:"round"`
	Stage              string                `json:"stage"`
	Base               string                `json:"base"`
	Head               string                `json:"head"`
	HeadTree           string                `json:"head_tree"`
	PacketBytes        int                   `json:"packet_bytes"`
	RequestedReviewers []string              `json:"requested_reviewers"`
	Reviewers          map[string]crReviewer `json:"reviewers"`
	FindingCount       int                   `json:"finding_count"`
}

type crReviewer struct {
	Status         string `json:"status"`
	Reason         string `json:"reason"`
	RequestedModel string `json:"requested_model"`
	ObservedModel  string `json:"observed_model"`
}

type crFinding struct {
	ID                 string `json:"id"`
	Reviewer           string `json:"reviewer"`
	Severity           string `json:"severity"`
	LinkKind           string `json:"link_kind"`
	IntroducedByChange string `json:"introduced_by_change"`
	Location           string `json:"location"`
	Claim              string `json:"claim"`
}

type crLedgerEntry struct {
	Action      string `json:"action"`
	Reviewer    string `json:"reviewer"`
	Reason      string `json:"reason"`
	Finding     string `json:"finding"`
	Disposition string `json:"disposition"`
	Commit      string `json:"commit"`
	Evidence    string `json:"evidence"`
	To          string `json:"to"`
	Of          string `json:"of"`
	UserQuote   string `json:"user_quote"`
}

type loadedRound struct {
	label    string // basename only: never write local absolute paths into the report
	meta     crRound
	stage    string
	findings []crFinding
	waives   map[string]string
	disps    map[string]crLedgerEntry
}

type roundGroupKey struct {
	stage, round, base, head string
}

type disputedItem struct {
	roundLabel, id, severity, disp, target, loc string
}

type roundGroup struct {
	key       roundGroupKey
	headTree  string
	rounds    []loadedRound
	requested []string
	completed map[string]crReviewer
	waived    map[string]string
}

// Import validates a chain of clean-review/round/v1 round directories against the repository's
// base..HEAD commits and finding dispositions, then writes a canonical review report under
// <private>/reviews/<tree12>.md so verify and brief recognize the review as fresh.
func Import(o ImportOptions) (r Report, code int, err error) {
	if len(o.RoundDirs) == 0 {
		return r, verify.ExitUsage, errors.New("no review round directories given")
	}
	top, err := gitx.Run(o.Dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return r, verify.GitFailure(err), fmt.Errorf("not inside a git work tree: %w", err)
	}
	root := strings.TrimRight(string(top), "\r\n")
	if r.Head, err = gitx.Peel(root, "HEAD", "commit"); err == nil {
		r.Base, err = verify.ResolveBase(root, r.Head, o.Base)
	}
	if err != nil {
		return r, verify.GitFailure(err), err
	}
	if r.Base == r.Head {
		return r, verify.ExitRefused, fmt.Errorf("base equals HEAD (%.7s); create a branch or pass --base <commit>", r.Head)
	}
	before, err := gitx.Capture(root)
	tree, terr := gitx.Peel(root, r.Head, "tree")
	private, perr := verify.PrivateDir(root)
	if errors.Is(perr, verify.ErrPrivateDirUsage) {
		return r, verify.ExitUsage, perr
	}
	if err = cmp.Or(err, terr, perr); err != nil || before.Head != r.Head {
		return r, verify.ExitChanged, cmp.Or(err, errors.New("HEAD moved while importing review"))
	}

	var loaded []loadedRound
	for _, dir := range o.RoundDirs {
		lr, lerr := loadRoundDir(dir)
		if lerr != nil {
			return r, verify.ExitUsage, lerr
		}
		loaded = append(loaded, lr)
		r.PacketBytes += lr.meta.PacketBytes
	}

	groups := groupRounds(loaded)
	var codeGroups []*roundGroup
	var problems []string
	var disputed []disputedItem
	counts := map[string]int{"fix": 0, "reject": 0, "defer": 0, "duplicate": 0}

	for _, g := range groups {
		if g.key.stage == "code" {
			codeGroups = append(codeGroups, g)
		}
		if len(g.completed) == 0 {
			problems = append(problems, fmt.Sprintf("round %s (%s): no completed reviewer", g.key.round, shortRange(g.key.base, g.key.head)))
		}
		for _, rev := range g.requested {
			_, okComp := g.completed[rev]
			_, okWaive := g.waived[rev]
			if !okComp && !okWaive {
				problems = append(problems, fmt.Sprintf("round %s (%s): reviewer %q neither completed nor waived", g.key.round, shortRange(g.key.base, g.key.head), rev))
			}
		}
		for _, lr := range g.rounds {
			fprobs, fdisp, fcode, ferr := checkFindings(root, r.Head, lr, counts)
			if ferr != nil {
				return r, fcode, ferr
			}
			problems = append(problems, fprobs...)
			disputed = append(disputed, fdisp...)
		}
	}

	if len(codeGroups) == 0 {
		problems = append(problems, "no code-stage review round provided")
	} else {
		for _, g := range codeGroups {
			if g.key.base == "" || g.key.head == "" || g.key.base == g.key.head {
				problems = append(problems, fmt.Sprintf("code round %s has empty or zero-diff range (%s)", g.key.round, shortRange(g.key.base, g.key.head)))
				continue
			}
			baseTree, err1 := gitx.Peel(root, g.key.base, "tree")
			headTree, err2 := gitx.Peel(root, g.key.head, "tree")
			if err := cmp.Or(err1, err2); err != nil {
				if ge, ok := errors.AsType[*gitx.Error](err); ok && ge.ExitCode > 0 {
					problems = append(problems, fmt.Sprintf("code round %s references unknown commit (%s)", g.key.round, shortRange(g.key.base, g.key.head)))
					continue
				}
				return r, verify.ExitChanged, err
			}
			if baseTree == headTree {
				problems = append(problems, fmt.Sprintf("code round %s has zero tree diff (%s)", g.key.round, shortRange(g.key.base, g.key.head)))
			}
		}
		first := codeGroups[0]
		if first.key.round != "impl" {
			problems = append(problems, fmt.Sprintf("first code round must be impl, got %q", first.key.round))
		}
		if first.key.base != r.Base {
			problems = append(problems, fmt.Sprintf("first code round base %.7s does not match resolved base %.7s", first.key.base, r.Base))
		}
		for i := 1; i < len(codeGroups); i++ {
			prev, cur := codeGroups[i-1], codeGroups[i]
			if cur.key.round != "delta" {
				problems = append(problems, fmt.Sprintf("follow-up code round %d must be delta, got %q", i+1, cur.key.round))
			}
			if cur.key.base != prev.key.head {
				problems = append(problems, fmt.Sprintf("broken code round chain: round %d base %.7s != previous head %.7s", i+1, cur.key.base, prev.key.head))
			}
		}
		last := codeGroups[len(codeGroups)-1]
		if groupHasFix(last) {
			problems = append(problems, fmt.Sprintf("last code round %s has fix dispositions; run a delta round covering the fixes", last.key.round))
		}
		if last.key.head != r.Head {
			actualLastTree, lerr := gitx.Peel(root, last.key.head, "tree")
			if lerr != nil {
				if ge, ok := errors.AsType[*gitx.Error](lerr); !ok || ge.ExitCode < 0 {
					return r, verify.ExitChanged, lerr
				}
			}
			if lerr != nil || actualLastTree != tree || (last.headTree != "" && last.headTree != tree) {
				problems = append(problems, fmt.Sprintf("last code round head %.7s does not cover HEAD %.7s", last.key.head, r.Head))
			}
		}
	}

	if len(problems) > 0 {
		return r, verify.ExitFail, fmt.Errorf("review import rejected:\n- %s", strings.Join(problems, "\n- "))
	}

	if after, err := gitx.Capture(root); err != nil || !before.Same(after) {
		return r, verify.ExitChanged, cmp.Or(err, errors.New("repository changed while importing review"))
	}

	last := codeGroups[len(codeGroups)-1]
	r.Stats = &verify.ReviewStats{
		Rounds: len(groups), Fixed: counts["fix"], Rejected: counts["reject"],
		Deferred: counts["defer"], Duplicate: counts["duplicate"],
	}
	r.Outcomes = buildImportedOutcomes(last, groups, counts, disputed)
	path := filepath.Join(private, "reviews", tree[:min(len(tree), 12)]+".md")
	if err = verify.WriteFile(path, formatReport(r)); err != nil {
		return r, verify.ExitChanged, err
	}
	r.Path = path
	return r, verify.ExitPass, nil
}

func loadRoundDir(dir string) (loadedRound, error) {
	label := filepath.Base(filepath.Clean(dir))
	rb, err := os.ReadFile(filepath.Join(dir, "round.json"))
	if err != nil {
		return loadedRound{}, fmt.Errorf("%s: read round.json: %w", label, err)
	}
	var meta crRound
	if err := json.Unmarshal(rb, &meta); err != nil {
		return loadedRound{}, fmt.Errorf("%s: parse round.json: %w", label, err)
	}
	if meta.Schema != cleanReviewSchema {
		return loadedRound{}, fmt.Errorf("%s: unsupported schema %q (want %q)", label, meta.Schema, cleanReviewSchema)
	}
	if meta.Round != "plan" && meta.Round != "impl" && meta.Round != "delta" {
		return loadedRound{}, fmt.Errorf("%s: unsupported round %q", label, meta.Round)
	}
	stage := meta.Stage
	if stage == "" {
		if meta.Round == "plan" {
			stage = "plan"
		} else {
			stage = "code"
		}
	}
	if stage != "plan" && stage != "code" {
		return loadedRound{}, fmt.Errorf("%s: unsupported stage %q", label, stage)
	}
	for _, rev := range meta.RequestedReviewers {
		if !safeIdent(rev) {
			return loadedRound{}, fmt.Errorf("%s: invalid reviewer name %q", label, rev)
		}
	}
	for _, rev := range slices.Sorted(maps.Keys(meta.Reviewers)) {
		if !safeIdent(rev) {
			return loadedRound{}, fmt.Errorf("%s: invalid reviewer name %q", label, rev)
		}
	}
	fb, err := os.ReadFile(filepath.Join(dir, "findings.json"))
	if err != nil {
		return loadedRound{}, fmt.Errorf("%s: read findings.json: %w", label, err)
	}
	var findings []crFinding
	if err := json.Unmarshal(fb, &findings); err != nil {
		return loadedRound{}, fmt.Errorf("%s: parse findings.json: %w", label, err)
	}
	waives := map[string]string{}
	disps := map[string]crLedgerEntry{}
	if lb, err := os.ReadFile(filepath.Join(dir, "ledger.jsonl")); err == nil {
		sc := bufio.NewScanner(strings.NewReader(string(lb)))
		sc.Buffer(make([]byte, 0, 64<<10), 4<<20)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var e crLedgerEntry
			if err := json.Unmarshal([]byte(line), &e); err != nil {
				return loadedRound{}, fmt.Errorf("%s: parse ledger.jsonl: %w", label, err)
			}
			switch e.Action {
			case "waive":
				if e.Reviewer != "" {
					if !safeIdent(e.Reviewer) {
						return loadedRound{}, fmt.Errorf("%s: invalid waived reviewer name %q", label, e.Reviewer)
					}
					waives[e.Reviewer] = "waived"
				}
			case "disposition":
				if e.Finding != "" {
					disps[e.Finding] = e
				}
			}
		}
		if err := sc.Err(); err != nil {
			return loadedRound{}, fmt.Errorf("%s: scan ledger.jsonl: %w", label, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return loadedRound{}, fmt.Errorf("%s: read ledger.jsonl: %w", label, err)
	}
	return loadedRound{label: label, meta: meta, stage: stage, findings: findings, waives: waives, disps: disps}, nil
}

func groupRounds(loaded []loadedRound) []*roundGroup {
	byKey := map[roundGroupKey]*roundGroup{}
	var order []*roundGroup
	for _, lr := range loaded {
		k := roundGroupKey{stage: lr.stage, round: lr.meta.Round, base: lr.meta.Base, head: lr.meta.Head}
		g, ok := byKey[k]
		if !ok {
			g = &roundGroup{key: k, headTree: lr.meta.HeadTree, completed: map[string]crReviewer{}, waived: map[string]string{}}
			byKey[k] = g
			order = append(order, g)
		}
		if g.headTree == "" {
			g.headTree = lr.meta.HeadTree
		}
		g.rounds = append(g.rounds, lr)
		for _, rev := range lr.meta.RequestedReviewers {
			if !slices.Contains(g.requested, rev) {
				g.requested = append(g.requested, rev)
			}
		}
		for _, rev := range slices.Sorted(maps.Keys(lr.meta.Reviewers)) {
			if !slices.Contains(g.requested, rev) {
				g.requested = append(g.requested, rev)
			}
		}
		for rev, info := range lr.meta.Reviewers {
			if info.Status == "completed" {
				g.completed[rev] = info
			}
		}
		for rev, reason := range lr.waives {
			g.waived[rev] = reason
		}
	}
	return order
}

func checkFindings(root, head string, lr loadedRound, counts map[string]int) ([]string, []disputedItem, int, error) {
	var problems []string
	var disputed []disputedItem
	findingIDs := make(map[string]bool, len(lr.findings))
	for _, f := range lr.findings {
		findingIDs[f.ID] = true
	}
	for _, f := range lr.findings {
		d, ok := lr.disps[f.ID]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: undisposed finding %s (%s)", lr.label, f.ID, f.Severity))
			continue
		}
		switch d.Disposition {
		case "fix":
			if strings.TrimSpace(d.Commit) == "" || strings.TrimSpace(d.Evidence) == "" {
				problems = append(problems, fmt.Sprintf("%s: finding %s fix requires commit and evidence", lr.label, f.ID))
				continue
			}
			fixSHA, err := gitx.Peel(root, d.Commit, "commit")
			if err != nil {
				if ge, ok := errors.AsType[*gitx.Error](err); ok && ge.ExitCode > 0 {
					problems = append(problems, fmt.Sprintf("%s: finding %s fix commit %s does not exist", lr.label, f.ID, d.Commit))
					continue
				}
				return nil, nil, verify.ExitChanged, err
			}
			ancHead, err := gitx.IsAncestor(root, fixSHA, head)
			if err != nil {
				return nil, nil, verify.ExitChanged, err
			}
			if !ancHead {
				problems = append(problems, fmt.Sprintf("%s: finding %s fix commit %.7s is not an ancestor of HEAD", lr.label, f.ID, fixSHA))
				continue
			}
			if lr.stage == "code" && lr.meta.Head != "" {
				if fixSHA == lr.meta.Head {
					problems = append(problems, fmt.Sprintf("%s: finding %s fix commit %.7s is the reviewed commit itself", lr.label, f.ID, fixSHA))
					continue
				}
				ancRound, err := gitx.IsAncestor(root, lr.meta.Head, fixSHA)
				if err != nil {
					return nil, nil, verify.ExitChanged, err
				}
				if !ancRound {
					problems = append(problems, fmt.Sprintf("%s: finding %s fix commit %.7s does not descend from reviewed commit %.7s", lr.label, f.ID, fixSHA, lr.meta.Head))
					continue
				}
				roundTree, err1 := gitx.Peel(root, lr.meta.Head, "tree")
				fixTree, err2 := gitx.Peel(root, fixSHA, "tree")
				if err := cmp.Or(err1, err2); err != nil {
					return nil, nil, verify.ExitChanged, err
				}
				if fixTree == roundTree {
					problems = append(problems, fmt.Sprintf("%s: finding %s fix commit %.7s has the same tree as reviewed commit %.7s", lr.label, f.ID, fixSHA, lr.meta.Head))
					continue
				}
			}
			counts["fix"]++
		case "reject":
			if strings.TrimSpace(d.Evidence) == "" {
				problems = append(problems, fmt.Sprintf("%s: finding %s reject requires evidence", lr.label, f.ID))
				continue
			}
			loc, err := verifiedRepoLoc(root, head, f.Location)
			if err != nil {
				return nil, nil, verify.ExitChanged, err
			}
			disputed = append(disputed, disputedItem{lr.stage + "/" + lr.meta.Round, f.ID, validSeverity(f.Severity), "reject", "", loc})
			counts["reject"]++
		case "defer":
			if strings.TrimSpace(d.To) == "" {
				problems = append(problems, fmt.Sprintf("%s: finding %s defer requires target", lr.label, f.ID))
				continue
			}
			if ((f.LinkKind != "" && f.LinkKind != "none") || f.IntroducedByChange == "yes") && strings.TrimSpace(d.UserQuote) == "" {
				problems = append(problems, fmt.Sprintf("%s: finding %s defer of linked/introduced defect requires user_quote", lr.label, f.ID))
				continue
			}
			loc, err := verifiedRepoLoc(root, head, f.Location)
			if err != nil {
				return nil, nil, verify.ExitChanged, err
			}
			target := strings.TrimSpace(d.To)
			if !safeTarget(target) {
				target = ""
			}
			disputed = append(disputed, disputedItem{lr.stage + "/" + lr.meta.Round, f.ID, validSeverity(f.Severity), "defer", target, loc})
			counts["defer"]++
		case "duplicate":
			if d.Of == "" || d.Of == f.ID || !findingIDs[d.Of] {
				problems = append(problems, fmt.Sprintf("%s: finding %s duplicate references invalid target %q", lr.label, f.ID, d.Of))
				continue
			}
			target, ok := lr.disps[d.Of]
			if !ok || target.Disposition == "" || target.Disposition == "duplicate" {
				problems = append(problems, fmt.Sprintf("%s: finding %s duplicate target %q has no non-duplicate disposition", lr.label, f.ID, d.Of))
				continue
			}
			counts["duplicate"]++
		default:
			problems = append(problems, fmt.Sprintf("%s: finding %s has invalid disposition %q", lr.label, f.ID, d.Disposition))
		}
	}
	return problems, disputed, verify.ExitPass, nil
}

func buildImportedOutcomes(last *roundGroup, groups []*roundGroup, counts map[string]int, disputed []disputedItem) []Outcome {
	names := append([]string(nil), last.requested...)
	for rev := range last.completed {
		if !slices.Contains(names, rev) {
			names = append(names, rev)
		}
	}
	slices.Sort(names)

	var summary strings.Builder
	fmt.Fprintf(&summary, "Imported from %s (%d round groups; findings: %d fixed, %d rejected, %d deferred, %d duplicate).\n",
		cleanReviewSchema, len(groups), counts["fix"], counts["reject"], counts["defer"], counts["duplicate"])
	for _, g := range groups {
		var revList []string
		for _, rn := range g.requested {
			if info, ok := g.completed[rn]; ok {
				model := cmp.Or(info.ObservedModel, info.RequestedModel)
				if safeIdent(model) {
					revList = append(revList, fmt.Sprintf("%s(%s)=completed", rn, model))
				} else {
					revList = append(revList, rn+"=completed")
				}
			} else if _, ok := g.waived[rn]; ok {
				revList = append(revList, rn+"=waived")
			}
		}
		fmt.Fprintf(&summary, "- %s/%s %s: %s\n", g.key.stage, g.key.round, shortRange(g.key.base, g.key.head), strings.Join(revList, ", "))
	}
	if len(disputed) > 0 {
		fmt.Fprintf(&summary, "\nDisputed findings (%d):\n", len(disputed))
		for _, d := range disputed {
			id := "finding"
			if safeIdent(d.id) {
				id = "`" + d.id + "`"
			}
			fmt.Fprintf(&summary, "- %s %s%s %s%s%s\n", d.roundLabel, id,
				optWrap(d.severity, " [", "]"), d.disp, optWrap(d.target, " -> `", "`"), optWrap(d.loc, " (`", "`)"))
		}
	}

	out := make([]Outcome, 0, len(names))
	summaryText := summary.String()
	for _, name := range names {
		if info, ok := last.completed[name]; ok {
			model := cmp.Or(info.ObservedModel, info.RequestedModel)
			body := summaryText
			if safeIdent(model) {
				body = fmt.Sprintf("model: `%s`\n\n%s", model, body)
			}
			out = append(out, Outcome{Reviewer: name, Status: "ok", Output: body})
		} else if _, ok := last.waived[name]; ok {
			out = append(out, Outcome{Reviewer: name, Status: "waived", Output: summaryText})
		}
	}
	return out
}

func groupHasFix(g *roundGroup) bool {
	for _, lr := range g.rounds {
		for _, f := range lr.findings {
			if lr.disps[f.ID].Disposition == "fix" {
				return true
			}
		}
	}
	return false
}

func allBytes(s string, ok func(byte) bool) bool {
	for i := 0; i < len(s); i++ {
		if !ok(s[i]) {
			return false
		}
	}
	return len(s) > 0
}

func safeIdent(s string) bool {
	return len(s) <= 80 && allBytes(s, func(c byte) bool {
		return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '_' || c == '-'
	})
}

func shortHex(s string) string {
	if len(s) >= 7 && allBytes(s, func(c byte) bool {
		return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
	}) {
		return s[:7]
	}
	return "invalid"
}

func shortRange(base, head string) string { return shortHex(base) + ".." + shortHex(head) }

func optWrap(v, pre, suf string) string {
	if v == "" {
		return ""
	}
	return pre + v + suf
}

func validSeverity(s string) string {
	if v := strings.ToLower(strings.TrimSpace(s)); slices.Contains([]string{"blocker", "critical", "major", "high", "medium", "minor", "low", "nit"}, v) {
		return v
	}
	return ""
}

func isDigits(s string) bool { return allBytes(s, func(c byte) bool { return c >= '0' && c <= '9' }) }

func safeTarget(s string) bool {
	return (strings.HasPrefix(s, "#") && len(s) <= 12 && isDigits(s[1:])) || safeIdent(s)
}

func verifiedRepoLoc(root, head, loc string) (string, error) {
	loc = strings.TrimSpace(loc)
	if loc == "" || len(loc) > 200 || strings.HasPrefix(loc, "/") || strings.HasPrefix(loc, "~") ||
		strings.Contains(loc, "..") || strings.Contains(loc, "\\") || strings.Contains(loc, "://") ||
		strings.ContainsAny(loc, " \t\r\n\x00`") {
		return "", nil
	}
	path, span, hasSpan := strings.Cut(loc, ":")
	if path == "" || (hasSpan && !validLineSpan(span)) {
		return "", nil
	}
	out, err := gitx.Run(root, "cat-file", "-t", head+":"+path)
	if err != nil {
		if ge, ok := errors.AsType[*gitx.Error](err); ok && ge.ExitCode > 0 {
			return "", nil
		}
		return "", err
	}
	if strings.TrimSpace(string(out)) != "blob" {
		return "", nil
	}
	return loc, nil
}

func validLineSpan(s string) bool {
	a, b, hasDash := strings.Cut(s, "-")
	return len(s) <= 24 && isDigits(strings.TrimPrefix(a, "L")) && (!hasDash || isDigits(strings.TrimPrefix(b, "L")))
}
