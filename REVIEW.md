# Review rules

Rules for reviewing a change to this repository, taken from `AGENTS.md`, `docs/design.md` and `docs/workflow.md`. Report a break of one of them the way the review instructions ask: the rule, a failure scenario, and `path:line`.

## Flag

- **A pass that was not observed.** Exit 0 is the only pass. Flag any path that reports a pass, `ok` or a fresh review when a command or a git call did not start, was killed by a signal, failed, or did not run.
- **Changed exit codes.** In `internal/gitx`, the verdict logic and the exit codes, flag any change in what an exit code means, and any git failure read as an answer.
- **Review isolation.** The snapshot is written from the bytes Git stores (`git ls-tree` and `git cat-file --batch`, never `git archive`), symlinks become plain files, reviewers run with `GIT_DIR=/dev/null`, diffs use `--no-ext-diff --no-textconv`, and the original must be unchanged after a review. Flag any change that lets repository attributes run a program, lets a reviewer read outside the snapshot, or lets a review that changed the original count.
- **Shell strings.** The binary runs programs as argv through `os/exec`, and git is the user's `git` CLI. Flag production code that builds a command line as one string, runs `sh -c`, or reaches Git any other way. A test may pass `sh -c` as the command `verify` checks.
- **Bytes that can differ between runs.** The same repository state and inputs give the same bytes. Flag map order, directory order or the clock reaching output; the clock may only measure a duration.
- **Work the binary does not do.** It calls a model only inside `assay-harness review`, and it does not choose Tracks, gate merges, estimate cost, record events or store prompts. Flag code that does any of these. Handing the facts to the post-verify hook's program is not recording.
- **Compatibility code.** Flag a second rule version, a reader for an old format, a deprecated flag, or an old path kept after a behaviour change.
- **A guard for a state that should not exist.** Flag a check added where the fix is to remove what produces the state.
- **A new dependency.** Flag a `require`, a `go.work`, or anything outside the Go standard library.
- **Tests that fake Git or pin wording.** Flag a mock or fake of `git`, and a test that asserts the wording of a document.
- **English where English is required.** Code, comments, `AGENTS.md` and `SKILL.md` are in English. Flag Korean prose there, and an English and a Korean README that say different things. The facts line's own Korean words, in the strings that write it and in tests or comments that quote them, are data, not prose.
- **Private material.** Flag a commit message, pull request body or document that quotes a conversation, a local configuration path, a private plan, or anything under `.local/`.

## Safe paths

- Run programs with `exec.Command(name, args...)`.
- Sort anything built from a map or a directory listing before it is written.
- Test against real `git init` repositories in `t.TempDir()`, with small fake executables only for reviewer CLIs.

## Do not flag

- **Windows.** The targets are macOS and Linux only. Do not ask for native Windows code paths.
- **Korean where it belongs.** `docs/`, `README.ko.md`, the facts line and the brief template (`internal/verify/brief.md`) are in Korean on purpose.
- **Code kept short for the line budget.** Production Go has a hard cap of 1,200 lines and test Go 1,500. Do not ask to split code into helpers or spell it out longer unless the short form hides a defect.
- **More options as a fix.** Do not propose a new configuration key, flag, retry, fallback or format version as the fix: the design keeps one configuration key (`docs/design.md` §0), no retries or fallbacks (§7-8) and no rule versions (§9-2). A missing error path is still a defect; report it as one.
