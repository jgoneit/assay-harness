// Command assay-harness verifies a change and writes the facts of its brief.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jgoneit/assay-harness/internal/review"
	"github.com/jgoneit/assay-harness/internal/verify"
)

const usage = `usage: assay-harness <command> [arguments]

commands:
  verify   run the verification command on a clean commit and write the brief's facts
  review   ask read-only reviewers about HEAD's change and write their report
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
	case "verify":
		return runVerify(args[1:], stdout, stderr)
	case "review": // docs/design.md §7; -h and extra arguments exit 2, like verify
		fs, o := flag.NewFlagSet("assay-harness review", flag.ContinueOnError), review.RunOptions{Dir: ".", Stderr: stderr}
		fs.SetOutput(stderr)
		fs.StringVar(&o.Base, "base", "", "commit to compare against (default: as verify)")
		fs.Func("context", "notes for the reviewers, added to the packet", func(s string) (err error) { o.Context, err = filepath.Abs(s); return err })
		fs.Func("reviewer", "claude, codex or agy; repeatable (default: reviewers in .assay-harness.json)", func(s string) error { o.Reviewers = append(o.Reviewers, s); return nil })
		if err := fs.Parse(args[1:]); err != nil || fs.NArg() > 0 {
			fmt.Fprintln(stderr, "usage: assay-harness review [--base <ref>] [--context <file>] [--reviewer <name>]...")
			return verify.ExitUsage
		}
		r, code, err := review.Run(o)
		if err != nil {
			fmt.Fprintf(stderr, "assay-harness review: %v\n", err)
		}
		if r.Path != "" { // no report, no statuses: the review was refused or its output discarded
			fmt.Fprintln(stdout, r.Path)
			for _, x := range r.Outcomes {
				fmt.Fprintf(stdout, "%s: %s\n", x.Reviewer, x.Status)
			}
		}
		return code
	default:
		fmt.Fprintf(stderr, "assay-harness: unknown command %q\n%s", args[0], usage)
		return 2
	}
}

// runVerify parses `verify [--base <ref>] [--brief <path>] [--allow-dirty] [--] <cmd> [args...]`,
// rewrites the brief's facts block and prints it after the command's own output.
func runVerify(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("assay-harness verify", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "commit to compare against (default: the merge base with origin/HEAD, then main)")
	allowDirty := fs.Bool("allow-dirty", false, "run with uncommitted changes; the result is then not evidence")
	brief := fs.String("brief", filepath.Join(verify.Private, "brief.md"), "brief to write the facts into, relative to the repository top")
	if err := fs.Parse(args); err != nil {
		return verify.ExitUsage // -h included: only a run that passed exits 0
	}
	r, code, err := verify.Run(verify.Options{Dir: ".", Base: *base, AllowDirty: *allowDirty,
		Command: fs.Args(), Stdout: stdout, Stderr: stderr})
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness verify: %v\n", err)
	}
	if code != verify.ExitPass && code != verify.ExitFail {
		return code
	}
	path := *brief
	if !filepath.IsAbs(path) {
		path = filepath.Join(r.Root, path)
	}
	refs, err := verify.Brief(path, r)
	if err != nil { // no facts are printed: the brief checks they report did not run
		fmt.Fprintf(stderr, "assay-harness verify: brief: %v\n", err)
		return verify.ExitUsage
	}
	fmt.Fprintln(stdout, verify.Facts(r, refs))
	return code
}
