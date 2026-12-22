# Contributing

Bug reports, documentation improvements, and focused pull requests are welcome.

## Reporting a Bug

Open an [issue](https://github.com/Benjamin142857/tasktimer/issues) with:

- Your Go version, operating system, and relevant `GODEBUG` settings.
- A minimal reproduction, expected behavior, and actual behavior.
- Race detector output or a stack trace, when applicable.

## Making a Change

1. Fork the repository and create a branch for your change.
2. Keep changes focused and preserve the documented task and shutdown contract.
3. Add a regression test for behavior changes. Prefer channels for coordinating concurrent tests rather than relying only on sleeps.
4. Format changed Go files with `gofmt` and run:

   ```sh
   go test -race -count=1 -timeout=120s ./...
   go vet ./...
   go build ./examples/...
   ```

5. Update both READMEs and API comments if the public behavior changes. Record notable user-facing changes under `Unreleased` in [CHANGELOG.md](CHANGELOG.md), using the appropriate `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, or `Security` section. Mark breaking changes and explain how callers should migrate.
6. Open a pull request describing the problem, the change, and how it was tested.

The minimum supported Go version is declared in [go.mod](go.mod). Changes should work on that version as well as the latest stable Go release. Keep the library free of third-party runtime dependencies unless a dependency is necessary and discussed in the pull request.

By contributing, you agree that your contributions are licensed under this project's [MIT license](LICENSE).

## Changelog and Releases

Keep unreleased changes at the top of [CHANGELOG.md](CHANGELOG.md). When publishing a release, move those entries into a versioned section with the actual release date (`YYYY-MM-DD`) and create a fresh `Unreleased` section. Do not assign a version or release date before publication. Summarize changes that matter to users rather than listing every commit.
