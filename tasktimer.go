package tasktimer

import (
	"context"
	"sync"
	"time"
)

// TaskTimer 定时任务管理器
//
// 默认同步制, fn任务本身若执行时间 > interval 会阻塞定时器, 以满足一些不能多fn同时在执行的需求,
// 若需要实现异步任务不阻塞定时器，请在 fn 本体来实现异步逻辑
type TaskTimer struct {
	// isRun 定时器是否还在运行
	isRun bool

	// tk time.ticker
	tk *time.Ticker

	// duration 定时器周期
	interval time.Duration

	// lock 状态锁, 避免并发 Run/Stop 导致并发安全
	lock sync.Mutex

	// fn 任务体
	fn func()

	// ctxCancel 终止定时协程的 ctx cancel
	ctxCancel context.CancelFunc
}

// NewTaskTimer 新建定时任务管理器
func NewTaskTimer(fn func(), interval time.Duration) *TaskTimer {
	return &TaskTimer{
		isRun:    false,
		interval: interval,
		fn:       fn,
	}
}

// Run 运行定时器
func (tr *TaskTimer) Run() {
	tr.lock.Lock()
	defer tr.lock.Unlock()
	if tr.isRun {
		return
	}
	ctx, ctxCancel := context.WithCancel(context.Background())
	tr.ctxCancel = ctxCancel
	tr.tk = time.NewTicker(tr.interval)
	go func(ctx context.Context) {
		defer func() { tr.isRun = false }()
		for {
			select {
			case <-ctx.Done():
				tr.tk.Stop()
				return
			case <-tr.tk.C:
				tr.fn()
			}
		}
	}(ctx)
	tr.isRun = true
}

// Stop 关闭定时器 (关闭后可再次 Run)
func (tr *TaskTimer) Stop() {
	tr.lock.Lock()
	defer tr.lock.Unlock()
	if !tr.isRun {
		return
	}
	tr.ctxCancel()
}

// IsRunning 获取定时器当前运行状态
func (tr *TaskTimer) IsRunning() bool {
	return tr.isRun
}

// GetInterval 获取定时器当前interval
func (tr *TaskTimer) GetInterval() time.Duration {
	return tr.interval
}

// ResetInterval 重置定时器当前interval (热重置)
func (tr *TaskTimer) ResetInterval(d time.Duration) {
	tr.lock.Lock()
	defer tr.lock.Unlock()
	if tr.isRun {
		tr.tk.Reset(d)
	}
	tr.interval = d
}
