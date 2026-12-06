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
