<p align="center">
  <img src="assets/tasktimer.svg" width="96" height="96" alt="TaskTimer logo">
</p>

<h1 align="center">TaskTimer</h1>

<p align="center">A small Go library for restartable periodic tasks with blocking shutdown and runtime interval changes.</p>

<p align="center">
  <a href="https://github.com/Benjamin142857/tasktimer/actions/workflows/ci.yml"><img src="https://github.com/Benjamin142857/tasktimer/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://pkg.go.dev/github.com/Benjamin142857/tasktimer"><img src="https://pkg.go.dev/badge/github.com/Benjamin142857/tasktimer.svg" alt="Go Reference"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.23%2B-00ADD8" alt="Go 1.23 or later"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-18794E" alt="MIT license"></a>
</p>

<p align="center">English | <a href="README.zh-CN.md">简体中文</a></p>

## Features

- Start, stop, and restart the same timer.
- Change the interval while running or stopped.
- Run tasks serially, without overlapping invocations.
- Wait for the current task to finish with blocking `Stop()`.
- Call methods concurrently from external goroutines.
- Standard library only; no third-party dependencies.

## Installation

Requires Go 1.23 or later.

```sh
go get github.com/Benjamin142857/tasktimer
```

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    "time"

    "github.com/Benjamin142857/tasktimer"
)

func main() {
    timer, err := tasktimer.NewTaskTimer(func() {
        fmt.Println("running task")
    }, time.Second)
    if err != nil {
        log.Fatal(err)
    }
    defer timer.Stop()

    timer.Run()
    time.Sleep(2500 * time.Millisecond)

    timer.ResetInterval(500 * time.Millisecond)
    time.Sleep(1500 * time.Millisecond)

    timer.Stop() // Wait for this run and its dispatched task to finish.
    fmt.Println("stopped:", !timer.IsRunning())

    timer.Run() // Restart using the configured 500 ms interval.
    time.Sleep(750 * time.Millisecond)
    timer.Stop()
    fmt.Println("stopped again")
}
```

The runnable version is in [examples/basic](examples/basic/main.go):

```sh
go run ./examples/basic
```

## API

| Function or method | Behavior |
| --- | --- |
| `NewTaskTimer(fn func(), interval time.Duration) (*TaskTimer, error)` | Creates a stopped timer. Returns `nil, error` if `fn == nil` or `interval <= 0`; otherwise returns the timer and a nil error. |
| `Run()` | Starts scheduling. Repeated calls while running have no effect. |
| `Stop()` | Cancels scheduling and waits for this run to finish. Repeated calls while stopped have no effect. |
| `ResetInterval(d time.Duration)` | Resets an active ticker or configures the next run. Panics if `d <= 0`, preserving the previous interval. |
| `IsRunning() bool` | Reports whether the timer is running; waits if `Stop()` is in progress. |
| `GetInterval() time.Duration` | Returns the configured interval; waits if `Stop()` is in progress. |

See the [Go API reference](https://pkg.go.dev/github.com/Benjamin142857/tasktimer) for package documentation and an executable example.

## Scheduling and Shutdown

- **First execution:** the first tick arrives after one interval; `Run()` does not invoke the task immediately.
- **Fixed cadence:** scheduling uses `time.Ticker`, not a delay measured from task completion. Slow tasks can cause ticks to be dropped, and another invocation may follow soon after a slow task returns. Execution is not guaranteed at exact wall-clock times.
- **Interval changes:** resetting a running ticker starts a new interval countdown. It does not interrupt a task already dispatched. An interval set while stopped takes effect on the next `Run()`.
- **Blocking stop:** `Stop()` requests cancellation and waits for the worker to exit. It cannot interrupt a task; a task that never returns prevents shutdown. Cancellation does not take priority over a ready tick, so further invocations are possible before cancellation is selected. After `Stop()` returns, that run cannot invoke the task again.
- **Concurrent control:** external calls are synchronized. While `Stop()` waits, other methods block, including both getters. A concurrent `Run()` may start a new run after the old one exits, so shutdown requires coordinating callers if the timer must remain stopped.

## Task Contract

> Do not synchronously call methods on a timer from its own task, or wait for another goroutine that calls those methods. This can deadlock with `Stop()`; calling `Stop()` directly from the task always waits on itself.

Use external goroutines to control the timer. Keep tasks bounded so blocking shutdown can complete. `Stop()` only waits for `fn` to return; if `fn` launches asynchronous work, the caller must manage that work's lifetime and overlap separately.

Task panics are not recovered by the library. Handle any expected recovery inside the task. Construct timers with `NewTaskTimer`; the zero value is not usable. Do not copy a `TaskTimer` after first use.

Go 1.23 introduced stronger ticker stop/reset guarantees. Those semantics also depend on the consuming application's `go.mod` directive and `GODEBUG` settings; avoid forcing legacy timer behavior with `asynctimerchan=1`.

## Development

```sh
go test -race -count=1 -timeout=120s ./...
go vet ./...
go build ./examples/...
```

The race detector requires a supported platform and C toolchain. GitHub Actions runs these checks on Linux and Windows with Go 1.23 and the latest stable Go release.

See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution guidelines.

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for notable changes and API migration notes.

## License

[MIT](LICENSE). The project icon in [assets/tasktimer.svg](assets/tasktimer.svg) is included under the same license.
