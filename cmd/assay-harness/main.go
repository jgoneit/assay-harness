// Command assay-harness captures baselines, verifies changes on clean commits, refreshes
// inspection briefs, and runs or imports read-only code reviews.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/jgoneit/assay-harness/internal/config"
	"github.com/jgoneit/assay-harness/internal/gitx"
	"github.com/jgoneit/assay-harness/internal/review"
	"github.com/jgoneit/assay-harness/internal/verify"
)

const usage = `usage: assay-harness <command> [arguments]

commands:
  baseline  capture a check run at the base commit for later regression deltas
  verify    run the verification command on a clean commit and write the brief's facts
  brief     refresh brief references and review status without re-running tests
  review    ask read-only reviewers about HEAD's change, or import clean-review rounds
  version   print the assay-harness version
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, versionString())
		return 0
	case "baseline":
		return runBaseline(args[1:], stdout, stderr)
	case "verify":
		return runVerify(args[1:], stdout, stderr)
	case "brief":
		return runBrief(args[1:], stdout, stderr)
	case "review":
		return runReview(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "assay-harness: unknown command %q\n%s", args[0], usage)
		return 2
	}
}

func versionString() string {
	rev := ""
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				rev = " (" + s.Value[:7] + ")"
				break
			}
		}
	}
	return "assay-harness v" + verify.Version + rev
}

func resolveLangForDir(dir, flagLang string) (string, error) {
	var cfgLang string
	if top, err := gitx.Run(dir, "rev-parse", "--show-toplevel"); err == nil {
		cfg, cerr := config.Load(strings.TrimSpace(string(top)))
		if cerr != nil {
			return "", cerr
		}
		cfgLang = cfg.Lang
	}
	return config.ResolveLang(flagLang, os.Getenv("ASSAY_HARNESS_LANG"), cfgLang)
}

func runBaseline(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("assay-harness baseline", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "base commit to capture (default: HEAD in-place, or merge-base with --worktree)")
	worktree := fs.Bool("worktree", false, "capture baseline inside a temporary detached worktree at base")
	langFlag := fs.String("lang", "", "output language: ko or en")
	if err := fs.Parse(args); err != nil {
		return verify.ExitUsage
	}
	lang, err := resolveLangForDir(".", *langFlag)
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness baseline: %v\n", err)
		return verify.ExitUsage
	}
	rec, path, code, err := verify.CaptureBaseline(verify.BaselineOptions{
		Dir: ".", Base: *base, Worktree: *worktree, Command: fs.Args(), Stdout: stdout, Stderr: stderr,
	})
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness baseline: %v\n", err)
		return code
	}
	if lang == "en" {
		status := "PASS"
		if !rec.Pass {
			status = fmt.Sprintf("FAIL (exit %d, %d parsed failures)", rec.ExitCode, len(rec.Failures))
		}
		fmt.Fprintf(stdout, "baseline %.7s · %s · %s\n%s\n", rec.Base, status, strings.Join(rec.Command, " "), path)
	} else {
		status := "통과"
		if !rec.Pass {
			status = fmt.Sprintf("실패 (exit %d, 실패 항목 %d건)", rec.ExitCode, len(rec.Failures))
		}
		fmt.Fprintf(stdout, "기준선 %.7s · %s · %s\n%s\n", rec.Base, status, strings.Join(rec.Command, " "), path)
	}
	return code
}

func runVerify(args []string, stdout, stderr io.Writer) (code int) {
	fs := flag.NewFlagSet("assay-harness verify", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "commit to compare against (default: merge base with origin/HEAD, origin/main, main, origin/master, master)")
	langFlag := fs.String("lang", "", "facts and template language: ko or en")
	if err := fs.Parse(args); err != nil {
		return verify.ExitUsage
	}
	lang, lerr := resolveLangForDir(".", *langFlag)
	if lerr != nil {
		fmt.Fprintf(stderr, "assay-harness verify: %v\n", lerr)
		return verify.ExitUsage
	}
	r, code, err := verify.Run(verify.Options{
		Dir: ".", Base: *base, Lang: lang, Command: fs.Args(), Stdout: stdout, Stderr: stderr,
	})
	var refs verify.Refs
	defer func() { verify.Hook(os.Getenv("ASSAY_HARNESS_POST_VERIFY_HOOK"), r, refs, code, stderr) }()
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness verify: %v\n", err)
	}
	if code != verify.ExitPass && code != verify.ExitFail {
		return code
	}
	if refs, err = verify.BriefLang(filepath.Join(r.Private, "brief.md"), r, lang); err != nil {
		fmt.Fprintf(stderr, "assay-harness verify: brief: %v\n", err)
		return verify.ExitUsage
	}
	fmt.Fprintln(stdout, verify.FactsLang(r, refs, lang))
	return code
}

func runBrief(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("assay-harness brief", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "commit to compare against (default: as verify)")
	langFlag := fs.String("lang", "", "facts and template language: ko or en")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: assay-harness brief [--base <ref>] [--lang ko|en]")
		return verify.ExitUsage
	}
	lang, err := resolveLangForDir(".", *langFlag)
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness brief: %v\n", err)
		return verify.ExitUsage
	}
	r, refs, code, err := verify.RefreshBrief(".", *base, lang)
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness brief: %v\n", err)
		return code
	}
	fmt.Fprintln(stdout, verify.FactsLang(r, refs, lang))
	if r.Observed {
		verify.Hook(os.Getenv("ASSAY_HARNESS_POST_VERIFY_HOOK"), r, refs, code, stderr)
	}
	return code
}

func runReview(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "import" {
		return runReviewImport(args[1:], stdout, stderr)
	}
	fs, o := flag.NewFlagSet("assay-harness review", flag.ContinueOnError), review.RunOptions{Dir: ".", Stderr: stderr}
	fs.SetOutput(stderr)
	fs.StringVar(&o.Base, "base", "", "commit to compare against (default: as verify)")
	fs.Func("context", "notes for the reviewers, added to the packet", func(s string) (err error) { o.Context, err = filepath.Abs(s); return err })
	fs.Func("reviewer", "claude or codex; repeatable (default: reviewers in .assay-harness.json)", func(s string) error { o.Reviewers = append(o.Reviewers, s); return nil })
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, "usage: assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...")
		return verify.ExitUsage
	}
	r, code, err := review.Run(o)
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness review: %v\n", err)
	}
	printReviewResult(stdout, r)
	return code
}

func runReviewImport(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("assay-harness review import", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "commit to compare against (default: as verify)")
	if err := fs.Parse(args); err != nil || fs.NArg() == 0 {
		fmt.Fprintln(stderr, "usage: assay-harness review import [--base <ref>] <round-dir>...")
		return verify.ExitUsage
	}
	r, code, err := review.Import(review.ImportOptions{Dir: ".", Base: *base, RoundDirs: fs.Args()})
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness review import: %v\n", err)
	}
	printReviewResult(stdout, r)
	return code
}

func printReviewResult(stdout io.Writer, r review.Report) {
	if r.Path == "" {
		return
	}
	fmt.Fprintln(stdout, r.Path)
	for _, x := range r.Outcomes {
		fmt.Fprintf(stdout, "%s: %s\n", x.Reviewer, x.Status)
	}
	if r.Stats != nil && r.Stats.Disputed() > 0 {
		fmt.Fprintf(stdout, "disputed: %d (%d rejected, %d deferred)\n", r.Stats.Disputed(), r.Stats.Rejected, r.Stats.Deferred)
	}
}
