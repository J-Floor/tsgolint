# J-Floor fork of tsgolint

This fork adds type-aware rules for J-OS. It adds files only and edits no
upstream file, so a merge from upstream cannot conflict.

## What it adds

- `internal/rules/must_use_result/`: a neverthrow Result must be used.
  Registered in `cmd/tsgolint/jos_rules.go`.
- `internal/sonar/` and 15 rules under `internal/rules/`: Go translations of
  SonarJS rules (SonarJS master @ 7d097df4), registered in
  `cmd/tsgolint/sonar_rules.go`. These files are under the SONAR
  Source-Available License v1.0, in `LICENSE-SONAR`. The rest of the repo
  keeps upstream's licence, in `LICENSE`.
- `.github/workflows/jos-release.yml`: on a `jos-v*` tag, builds
  `tsgolint-linux-amd64` and `tsgolint-darwin-arm64` and attaches them, with
  `SHA256SUMS`, to a GitHub Release.

J-OS runs this binary in tsgolint's `headless` mode from its own runner
script, next to stock oxlint. oxlint itself never loads it.

## Build and test

Needs the Go version in `go.mod`.

```sh
just init   # submodule, typescript-go patches, collections copy
go build -o tsgolint ./cmd/tsgolint
go test ./internal/rules/must_use_result/ ./internal/sonar/... ./internal/rules/<rule>/...
```

A cold build takes about 6.5 minutes and 3.5 GB of memory. `UPDATE_SNAPS=true`
rewrites the snapshot files under `internal/rule_tester/__snapshots__/`.
Review those changes by hand before you commit them.

## Release

Tag `jos-v<upstream version>-<n>`, for example `jos-v7.0.2009-1`, and push
the tag. Then update the tag and the sha256 values in J-OS's pin file.

## Rebase on upstream

Only when J-OS moves to a new TypeScript, or needs a checker fix: merge the
upstream tag that matches the oxlint version J-OS uses, run `just init`, build,
run the tests above, then release.

## Keeping ports current

Most J-OS rules are Go ports of third-party rules. `jos/ports.json` lists each
ported rule with its upstream package, pinned version and the upstream source
files it follows. `jos/watch.ts` compares those pins with npm and with the
upstream tsgolint tags.

The `jos-upstream-watch.yml` workflow runs on the first Monday of each month
and on demand. It only considers releases at least 7 days old. It opens:

- **One PR per upstream package** (`chore(port): <pkg> <old> -> <new>`, branch
  `jos-watch/<pkg>-<new>`), when a listed source file changed. The PR bumps the
  pin. Read the diff in the PR body and port the change into the Go package
  named in the body. Run the package's tests, then update the pin only if the
  port matches. The PR bumps the pin only, so the port itself is the work.
- **One compat data PR** (`chore(port): refresh compat data tables`). The
  workflow regenerates `internal/rules/compat/table.go` with
  `internal/rules/compat/tools/gen.ts`, and runs `go test` on the compat
  package. Data moves only within the major version it is pinned to. A new
  major is listed in the PR body and not applied.
- **One tsgolint merge PR** (`chore(port): record tsgolint base`) when
  upstream has a newer `v*` tag. The workflow merges the tag into a branch
  from `jos`. If the merge conflicts, the PR is a draft with the conflict list.

A PR is skipped when an open PR already uses its branch. A PR is also drafted
when the compat test fails.

Handle each kind:

- **agent-port** (MIT/ISC: solid, unicorn, boundaries, eslint-comments,
  compat, must-use-result, validate-html-nesting): the PR body has the full
  upstream diff. Port it by hand, keep the rule's Go tests green, then merge.
- **owner-port** (`eslint-plugin-sonarjs`, SONAR Source-Available licence):
  the PR lists the changed upstream file names and nothing else. Never paste
  Sonar source into a PR, a commit message or a comment. Read the upstream
  change locally and port it by hand. The watch never writes a diff for these
  packages.
- **jos** rules have no upstream and never appear in the watch.

The watch also checks the data packages, which compat's table depends on.

### GitHub App for the watch

`GITHUB_TOKEN` cannot create PRs in this org, so the workflow uses a GitHub
App token. The app is named after the watch, is installed on
`J-Floor/tsgolint` only, and has these permissions: Contents read and write,
Pull requests read and write, Workflows read and write, Metadata read. Its app
ID is in the repository variable `JOS_WATCH_CLIENT_ID` (the app's Client ID), and its private key is in
the secret `JOS_WATCH_APP_KEY`. The app's pushes and PRs trigger `jos-ci.yml`.

`jos-ci.yml` runs on every PR and push to `jos`: the build, `go vet`, the
tests of every package in `jos/ports.json`, and `bun test jos/`.
