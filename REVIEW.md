# Review rules

Rules for reviewing a change to this repository, taken from `AGENTS.md`. Report a break of one of them the way the review instructions ask: the rule, a failure scenario, and `path:line`.

## Flag

- **A pass that was not observed.** Exit 0 is the only pass. Flag any path that reports a pass, `ok` or a fresh review when a command or a git call did not start, was killed by a signal, failed, or did not run.
- **Shell strings.** Programs run as argv through `os/exec`, and git is the user's `git` CLI. Flag `sh -c`, command lines built as one string, and any other way of reaching Git.
- **Bytes that can differ between runs.** The same repository state and inputs give the same bytes. Flag map order, directory order or the clock reaching output; the clock may only measure a duration.
- **Compatibility code.** Flag a second rule version, a reader for an old format, a deprecated flag, or an old path kept after a behaviour change.
- **A guard for a state that should not exist.** Flag a check added where the fix is to remove what produces the state.
- **A new dependency.** Flag a `require`, a `go.work`, or anything outside the Go standard library.
- **Changed exit codes.** In `internal/gitx`, the verdict logic, review isolation and exit codes, flag any change in what an exit code means, and any git failure read as an answer.

## Safe paths

- Run programs with `exec.Command(name, args...)`.
- Sort anything built from a map or a directory listing before it is written.
- Test against real `git init` repositories in `t.TempDir()`, with small fake executables for reviewer CLIs.

## Do not flag

- **Windows.** The targets are macOS and Linux only. Do not ask for native Windows code paths.
- **Korean text.** `docs/`, `README.ko.md`, the facts line and the brief template are in Korean on purpose. Flag only an English and a Korean README that say different things.
- **Code kept short for the line budget.** Production Go has a hard cap of 1,200 lines and test Go 1,500. Do not ask to split code into helpers or spell it out longer unless the short form hides a defect.
- **More options.** Do not propose a new flag, configuration key, retry, fallback or format version; the design's non-goals (`docs/design.md` §9) rule them out. Report the defect itself instead.
