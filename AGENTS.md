# Project Development Guide

## Purpose

This repository is the Go version manager CLI (`gu`). It has high-side-effect operations
such as filesystem, network, and external command execution, so it defaults to **TDD:
writing tests as behavior specifications first, then implementing**.

## Relation to Global Rules

- Anything not covered here follows global `AGENTS.md` and parent repository (`ppm/AGENTS.md`)
  rules. On conflict, this document wins.
- This repository is public. Do not put internal dependencies, internal hostnames, or personal
  paths in code, docs, or tests.
- Never leave secrets in flag values, logs, or commits. Features needing secrets read them
  from files/environment variables and store them with `0600` permissions.
- User-facing strings (help, errors, progress messages) are Korean; code, identifiers,
  comments, and logs are English.
- When designing or reviewing new CLI behavior, use the `interface-standards` skill's
  `references/cli.md` checklist (clig.dev/POSIX/XDG), and run
  `scripts/cli_check.py -- <bin>` if needed.

## Work Order

1. Read the relevant modules and existing tests first.
2. Capture requirements and failure/edge cases as Given-When-Then.
3. Add a failing test first.
4. Write the minimal implementation that makes the test pass.
5. Refactor, then rerun tests.
6. Check side effects and rollback feasibility before and after the change.

## Testing Principles

- Every new behavior gets both success-path and failure-path tests.
- Use `t.TempDir()` for filesystem tests; never use the real home directory or system paths.
- Use `httptest.Server` or an injected HTTP client for network tests.
- Do not run external commands (`go`, `tar`, `sudo`, `pkgutil`, `winget`) in tests. Inject a
  command runner or use function seams to verify calls, arguments, retries, and errors.
- Tests must not depend on global state or execution order. Tests that change global
  functions/flags must restore them with `t.Cleanup`.
- Consider `t.Parallel()` when tests share no state.
- Verify errors beyond non-nil: check important final state, rollback, and error kind/message.
- Archive handling, symlinks, and deletion logic must first verify path traversal, symlink
  escape, and permission errors.
- Do not change expectations to match the implementation to weaken tests; decide the
  user-visible contract first.
- Help text, exit codes, and error messages are user contracts; lock them with regression tests.

## Commands to Run

Run at least the following after changes:

```bash
task verify        # gofmt check, go vet ./..., go test ./...
task test-race     # go test -race ./...
```

If `task` is unavailable, run the same commands directly.

```bash
gofmt -w <changed-go-files>
go test ./... -count=1
go vet ./...
go test -race ./...
```

In the pi environment, prefer `go_validation_bundle`; `execute=false` previews or
`--help`/dry-run output are not evidence of verification. Check coverage:

```bash
go test ./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

Current target is total statement coverage of 60% or more; keep core packages as high as
possible. Do not add meaningless tests just to raise coverage numbers.

## Design Principles

- Isolate external system boundaries via interfaces or function injection.
- The CLI returns errors via `RunE` and never calls `os.Exit` directly.
- Write output via `cmd.OutOrStdout()`/`cmd.ErrOrStderr()` or an injected writer.
- Install/delete preserves existing state on failure or rolls back clearly.
- System path deletion never bypasses the allowlist and safety checks.
- Do not grow package-level mutable state when adding features.
- Resolve home/root paths through `internal/guenv`, not `os.UserHomeDir()` directly.
- Clean up temp directories and partial artifacts on normal exit, error, and interrupt
  (SIGINT/SIGTERM).

## CLI Contract

When changing user-visible contracts, update README and CHANGELOG together.

- **Exit codes**: `main.go` uses only `cmd.ExitCode(err)`. `0` success, `1` runtime error,
  `2` usage error (`internal/cli.UsageError`), `130` interrupt (`context.Canceled`). Wrap new
  usage errors with `cli.NewUsageError(err)`.
- **Streams**: results on stdout; progress, status, warnings, errors, prompts, and issue
  hints on stderr. Library packages inject a writer instead of writing to process streams with
  `fmt.Print*` (see `installer.Options`).
- **Progress/color**: disabled when not a TTY or when `--quiet`/`--no-color`/`NO_COLOR`/
  `TERM=dumb`. Detect via `IsTerminal`/`IsTerminalWriter` in `internal/prompt`.
- **Help**: include examples and docs/issue links in `Long`. The adapter renders usage paths
  as full paths (`gu install [version]`). Flags whose default is not 0/false show
  `(기본값: ...)`; text is Korean.
- **Subcommand containers**: commands with only subcommands (`gu env`, `gu private`) print help
  with exit code 0 when given no arguments; unknown subcommands fail with exit code `2`.
- **Error messages**: explain in Korean what failed and why, and the next command to run. Show
  user input verbatim without normalization. No stack traces in default output.
- **Issue hint**: runtime errors (exit code 1) print a one-line repository issue link; omit it
  under `--quiet`.
- **`--json`**: output only JSON on stdout; progress messages go to stderr. Do not change the
  JSON shape of commands that have no new flag added.
- **Confirmation**: destructive operations go through `confirm(cmd, question)`. If
  confirmation is impossible in a non-interactive session, fail with a usage error (exit code
  2) that suggests `--yes`; if the user explicitly declines, print a notice and exit `0`.
  `--dry-run` prints only the plan without deleting/installing.
- **Flags**: add new global flags only to `GlobalOptions` in `cmd/globals.go` and register them
  in `registerGlobalFlags`. Removing existing flags/commands requires at least one minor
  release of deprecation warnings, then removal in a major release.

## Code Review Checklist

- [ ] Do tests describe requirements and edge cases first?
- [ ] Are normal, failure, cancel/retry, and partial failure scenarios covered?
- [ ] Do tests avoid real network/home directory/permissions/external commands?
- [ ] Does the change avoid corrupting existing installs or caches?
- [ ] Did you run gofmt, test, vet, and race on all changed files?
- [ ] Are there no coverage regressions or untested core paths?
- [ ] Does new output follow the stdout/stderr and exit code contracts?
- [ ] Do destructive operations have confirmation/`--yes`/`--dry-run` path tests?
- [ ] Are help/error messages in Korean and do they suggest the next command?
- [ ] Do docs (README/CHANGELOG/help) match actual behavior?

## Commit

Commit messages use an English Conventional Commits prefix with a Korean summary.

- `feat: ...` new feature
- `fix: ...` bug fix
- `test: ...` test-first scenario addition
- `refactor: ...` structural improvement preserving test behavior
- `docs: ...` documentation update
- `ci: ...` CI/quality gate change
- `chore: ...` other maintenance

Never report a change as complete without passing the actual tests.
