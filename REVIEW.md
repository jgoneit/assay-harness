# Review rules

Rules for reviewing a change to this repository, taken from `AGENTS.md`, `docs/design.md`, and `docs/workflow.md`. Report a break of one of them with the rule, a reproducible failure scenario, and `path:line`.

## Flag

- **A pass that was not observed.** Exit 0 is the only pass across `baseline`, `verify`, `brief`, `review`, and `review import`. Flag any path that reports pass, `ok`, zero regressions on unparsed failures, or a fresh review when a command or git call did not start, was killed, failed, left findings undisposed, or did not run.
- **Changed exit codes or `base == HEAD` silent pass.** Flag any undocumented change in exit-code meaning, any git failure read as an answer, or any path that allows `base == HEAD` to produce a silent zero-diff pass in `verify`, `brief`, `review`, or `review import`.
- **Review isolation & import integrity.** Snapshots must stream from the bytes Git stores (`git ls-tree` and `git cat-file --batch`, never `git archive`), symlinks become plain files, reviewers run with `GIT_DIR=/dev/null`, diffs use `--no-ext-diff --no-textconv`, and the original must be unchanged afterward. `review import` must reject broken commit chains, unaccounted reviewers, and undisposed or self-pointing findings, and must scrub leaked absolute paths from imported reports.
- **Shell strings.** The binary runs programs as argv through `os/exec`, and git is the user's `git` CLI. Flag production code that builds a command line as one string, runs `sh -c`, or reaches Git any other way. A test may pass `sh -c` as the checked command.
- **Bytes that can differ between runs.** Same repository state and inputs give identical bytes. Flag map order, directory order, or wall-clock timestamps reaching output; the clock may only measure durations.
- **Work the binary does not do.** It calls a model only inside `assay-harness review`, and does not choose Tracks, gate merges, estimate cost, record event history, or store prompts. Handing facts to the post-verify hook program is not recording.
- **Compatibility code.** Flag a second rule version, a reader for an old format, or a deprecated flag kept after a behaviour change.
- **A guard for a state that should not exist.** Flag a check added where the fix is to remove what produces the state.
- **A new Go dependency.** Flag a `require`, a `go.work`, or anything outside the Go standard library.
- **Tests that fake Git or pin wording.** Flag a mock or fake of `git`, and a test that asserts prose wording of documentation.
- **English where English is required.** Code, comments, `AGENTS.md`, `REVIEW.md`, and `SKILL.md` are in English. Flag Korean prose there, and an English and Korean README that say different things. The Korean facts strings and templates in `internal/verify` (and tests quoting them) are data, not prose.
- **Private material.** Flag a commit message, pull request body, report, or document that quotes a conversation, a local configuration path, a username, a private plan, or anything under `.local/`.

## Safe paths

- Run programs with `exec.Command(name, args...)` and kill process groups on timeout (`Setpgid: true`).
- Sort anything built from a map or directory listing before writing it.
- Test against real `git init` repositories in `t.TempDir()`, with small fake executables only for reviewer CLIs.

## Do not flag

- **Windows.** Targets are macOS and Linux only. Do not ask for native Windows code paths.
- **Korean where it belongs.** `docs/`, `README.ko.md`, `site/`, and the Korean facts strings/template (`internal/verify/brief.md`) are in Korean on purpose.
- **Code kept compact within budgets.** Production Go has a hard cap of 3,200 lines and test Go 3,200 lines. Do not ask to split code unnecessarily unless a short form hides a defect.
- **Unrequested retries or options.** Do not propose automatic retries, extra config keys beyond `reviewers` and `lang`, or format versions as a fix.
