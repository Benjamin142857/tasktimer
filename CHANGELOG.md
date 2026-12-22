# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Changes remain under `Unreleased` until a version is published.

## Unreleased

## v1.0.1 - 2026-12-22

### Added

- This changelog, with links from both READMEs and maintenance guidelines for contributors.

### Changed

- **Breaking:** `NewTaskTimer` now returns `(*TaskTimer, error)` instead of `*TaskTimer`. A nil task or non-positive interval returns `nil, error` instead of panicking. Callers must handle the error before using the timer; examples, tests, and documentation have been updated. `ResetInterval()` retains its existing panic behavior for invalid intervals.

## v1.0.0 - 2026-12-22

### Added

- Restartable periodic task scheduling with runtime interval changes and serial task execution.
- Go module configuration with Go 1.23 as the minimum supported version.
- English and Simplified Chinese READMEs, API documentation, runnable examples, and contribution guidelines.
- MIT license and a project icon.
- Linux and Windows CI checks using Go 1.23 and the latest stable Go release.
- Regression tests for parameter validation, blocking shutdown, restart, interval changes, and concurrent control and queries.

### Changed

- `Stop()` now blocks until the current run and its dispatched task finish. Other methods wait while stopping; tasks must not synchronously call their own timer's methods.

### Fixed

- Synchronize external state and interval queries with lifecycle and interval updates.
- Complete running-state cleanup before a blocking `Stop()` returns, allowing a subsequent `Run()` to restart reliably.
- Reject non-positive intervals in `ResetInterval()` consistently, whether running or stopped. Invalid resets still panic and leave the previous configuration unchanged.
