// Command assay-harness verifies changes and runs read-only model reviews.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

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

// runVerify parses `verify [--base <ref>] [--allow-dirty] [--] <cmd> [args...]` and prints the
// facts line after the command's own output.
func runVerify(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("assay-harness verify", flag.ContinueOnError)
	fs.SetOutput(stderr)
	base := fs.String("base", "", "ref to compare against (default: the merge base with origin/HEAD, then main)")
	allowDirty := fs.Bool("allow-dirty", false, "run with uncommitted changes; the result is then not evidence")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return verify.ExitUsage
	}
	command := fs.Args()
	r, code, err := verify.Run(verify.Options{Dir: ".", Base: *base, AllowDirty: *allowDirty,
		Command: command, Stdout: stdout, Stderr: stderr})
	if err != nil {
		fmt.Fprintf(stderr, "assay-harness verify: %v\n", err)
	}
	if code == verify.ExitPass || code == verify.ExitFail {
		fmt.Fprintln(stdout, verify.Summary(r, command))
	}
	return code
}
