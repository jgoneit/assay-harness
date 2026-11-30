// Command assay-harness verifies changes and runs read-only model reviews.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jgoneit/assay-harness/internal/verify"
)

const usage = `usage: assay-harness <command> [arguments]

commands:
  verify   run the verification command on a clean commit and write the brief's facts
  review   have other models review the change from a read-only snapshot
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
	case "review":
		fmt.Fprintf(stderr, "assay-harness: %s: not implemented yet\n", args[0])
		return 2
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
	fmt.Fprintln(stdout, verify.Facts(r, refs))
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness verify: brief: %v\n", err)
		return verify.ExitUsage
	}
	return code
}
