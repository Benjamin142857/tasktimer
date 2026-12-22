<p align="center">
  <img src="assets/tasktimer.svg" width="96" height="96" alt="TaskTimer 项目图标">
</p>

<h1 align="center">TaskTimer</h1>

<p align="center">一个轻量的 Go 周期任务库，支持重复启停、阻塞停止和运行时修改间隔。</p>

<p align="center">
  <a href="https://github.com/Benjamin142857/tasktimer/actions/workflows/ci.yml"><img src="https://github.com/Benjamin142857/tasktimer/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://pkg.go.dev/github.com/Benjamin142857/tasktimer"><img src="https://pkg.go.dev/badge/github.com/Benjamin142857/tasktimer.svg" alt="Go API 文档"></a>
  <a href="go.mod"><img src="https://img.shields.io/badge/Go-1.23%2B-00ADD8" alt="Go 1.23 及以上"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-18794E" alt="MIT 许可证"></a>
</p>

<p align="center"><a href="README.md">English</a> | 简体中文</p>

## 特性

- 同一个定时器可以启动、停止和重新启动。
- 运行中或停止时均可修改间隔。
- 串行执行任务，避免任务重叠。
- `Stop()` 阻塞等待本轮任务和调度结束。
- 支持外部多个 goroutine 并发调用方法。
- 仅使用 Go 标准库，无第三方依赖。

## 安装

需要 Go 1.23 或更新版本。

```sh
go get github.com/Benjamin142857/tasktimer
```

## 快速开始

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

    timer.Stop() // 等待本轮调度及已派发的任务结束。
    fmt.Println("stopped:", !timer.IsRunning())

    timer.Run() // 按当前配置的 500 ms 间隔重新启动。
    time.Sleep(750 * time.Millisecond)
    timer.Stop()
    fmt.Println("stopped again")
}
```

可运行示例位于 [examples/basic](examples/basic/main.go)：

```sh
go run ./examples/basic
```

## API

| 函数或方法 | 行为 |
| --- | --- |
| `NewTaskTimer(fn func(), interval time.Duration) (*TaskTimer, error)` | 创建停止状态的定时器。`fn == nil` 或 `interval <= 0` 时返回 `nil, error`；合法时返回定时器和 nil 错误。 |
| `Run()` | 启动调度，运行中重复调用无效果。 |
| `Stop()` | 取消调度并等待本轮运行结束，已停止时重复调用无效果。 |
| `ResetInterval(d time.Duration)` | 重置运行中的 ticker，或配置下一轮周期。`d <= 0` 时 panic，原间隔保持不变。 |
| `IsRunning() bool` | 查询运行状态；停止过程中会等待 `Stop()` 完成。 |
| `GetInterval() time.Duration` | 返回当前配置的间隔；停止过程中会等待 `Stop()` 完成。 |

完整注释和可执行示例见 [Go API 文档](https://pkg.go.dev/github.com/Benjamin142857/tasktimer)。

## 调度与停止语义

- **首次执行：** `Run()` 不立即调用任务，第一个 tick 在一个间隔后到达。
- **固定节拍：** 使用 `time.Ticker`，不是任务完成后再延时一个间隔。慢任务可能导致 tick 被丢弃，任务结束后也可能很快再次执行，不保证精确的墙上时钟执行时间。
- **修改间隔：** 运行中重置 ticker 后重新计算间隔，不中断已派发的任务；停止时修改的间隔在下一次 `Run()` 时生效。
- **阻塞停止：** `Stop()` 发出取消请求后等待调度退出，不强行中断任务。任务始终不返回时，停止也会一直等待。取消分支不优先于已就绪的 tick，因此实际选中取消分支前仍可能执行任务；`Stop()` 返回后，本轮调度不会再执行任务。
- **并发控制：** 外部方法调用有同步保护。`Stop()` 等待期间，其余方法也会阻塞，包括两个只读查询方法。并发调用的 `Run()` 可以在旧调度结束后启动新一轮；如果要求定时器持续保持停止，需要由调用方协调启停请求。

## 任务约定

> 不要在任务内部同步调用同一个定时器的方法，也不要等待另一个会调用这些方法的 goroutine，否则可能与外部 `Stop()` 相互等待。任务直接调用 `Stop()` 会等待自身而死锁。

请在外部控制定时器，并确保任务能够在有限时间内结束。`Stop()` 只等待 `fn` 返回；如果任务自行启动异步工作，需要自行管理这些工作的生命周期和重叠执行。

库不会 recover 任务的 panic，需要时请在任务内部处理。必须使用 `NewTaskTimer` 构造定时器，不支持直接使用零值；`TaskTimer` 首次使用后不可复制。

Go 1.23 加强了 ticker 停止和重置后的旧 tick 保证。这些语义也取决于最终应用的 `go.mod` 版本声明和 `GODEBUG` 配置，请避免通过 `asynctimerchan=1` 强制启用旧行为。

## 开发与测试

```sh
go test -race -count=1 -timeout=120s ./...
go vet ./...
go build ./examples/...
```

竞态检测需要平台支持及 C 工具链。GitHub Actions 配置了 Linux、Windows，以及 Go 1.23 和最新稳定版的检查。

贡献说明见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 更新日志

重要变更及 API 迁移说明见 [CHANGELOG.md](CHANGELOG.md)。

## 许可证

采用 [MIT 许可证](LICENSE)。[assets/tasktimer.svg](assets/tasktimer.svg) 中的项目图标同样采用该许可证。
