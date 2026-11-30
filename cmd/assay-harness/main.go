// Command assay-harness verifies changes and runs read-only model reviews.
package main

import (
	"fmt"
	"io"
	"os"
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
	case "verify", "review":
		fmt.Fprintf(stderr, "assay-harness: %s: not implemented yet\n", args[0])
		return 2
	default:
		fmt.Fprintf(stderr, "assay-harness: unknown command %q\n%s", args[0], usage)
		return 2
	}
}
