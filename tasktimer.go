package tasktimer

import (
	"context"
	"errors"
	"sync"
	"time"
)

// TaskTimer runs a task serially on a time.Ticker schedule.
// Slow tasks may cause ticks to be dropped; tasks never overlap unless fn starts
// its own goroutines. Stop does not wait for goroutines started by fn.
//
// Methods are safe for concurrent external use. A task must not synchronously
// call methods on its own TaskTimer: it may deadlock with Stop.
// Construct a TaskTimer with NewTaskTimer. The zero value is not usable, and a
// TaskTimer must not be copied after first use.
type TaskTimer struct {
	// isRun 定时器是否还在运行
	isRun bool

	// tk time.ticker
	tk *time.Ticker

	// duration 定时器周期
	interval time.Duration

	// lock 状态锁, 避免并发 Run/Stop 导致并发安全
	lock sync.RWMutex

	// wg 用于 Stop 时阻塞直到真正的停止
	wg sync.WaitGroup

	// fn 任务体
	fn func()

	// ctxCancel 终止定时协程的 ctx cancel
	ctxCancel context.CancelFunc
}

// NewTaskTimer creates a stopped timer. It returns a nil timer and an error if
// fn is nil or interval <= 0.
func NewTaskTimer(fn func(), interval time.Duration) (*TaskTimer, error) {
	if fn == nil {
		return nil, errors.New("tasktimer: nil task")
	}
	if interval <= 0 {
		return nil, errors.New("tasktimer: non-positive interval")
	}
	return &TaskTimer{
		isRun:    false,
		interval: interval,
		fn:       fn,
	}, nil
}

// Run starts the timer. The first tick arrives after the configured interval.
// Calling Run on a running timer has no effect. If Stop holds the lock, Run waits
// for it to finish before starting a new run.
func (tr *TaskTimer) Run() {
	tr.lock.Lock()
	defer tr.lock.Unlock()
	if tr.isRun {
		return
	}
	ctx, ctxCancel := context.WithCancel(context.Background())
	tr.ctxCancel = ctxCancel
	tr.tk = time.NewTicker(tr.interval)
	tr.wg.Add(1)
	go func(ctx context.Context) {
		defer func() {
			// Stop holds lock until Wait returns; publish state before Done.
			tr.isRun = false
			tr.wg.Done()
		}()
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

// Stop cancels scheduling and blocks until the task and this run have finished.
// Cancellation does not interrupt fn or take priority over an already ready tick.
// If fn never returns, Stop blocks indefinitely. Other methods block while Stop
// waits. Calling Stop on a stopped timer has no effect; Run can start it again.
// Another concurrent caller may restart the timer after this run finishes.
// Stop must not be called synchronously from fn.
func (tr *TaskTimer) Stop() {
	tr.lock.Lock()
	defer tr.lock.Unlock()
	if !tr.isRun {
		return
	}
	tr.ctxCancel()
	tr.wg.Wait()
}

// IsRunning reports whether the timer is running. It waits for an ongoing Stop
// to finish, so it cannot be used to observe a task while Stop is waiting for it.
func (tr *TaskTimer) IsRunning() bool {
	tr.lock.RLock()
	defer tr.lock.RUnlock()
	return tr.isRun
}

// GetInterval returns the configured interval. It blocks while Stop waits.
func (tr *TaskTimer) GetInterval() time.Duration {
	tr.lock.RLock()
	defer tr.lock.RUnlock()
	return tr.interval
}

// ResetInterval changes the interval. For a running timer, it resets the ticker
// so its next tick arrives after d. For a stopped timer, it configures the next
// Run. It does not interrupt a task already dispatched and blocks while Stop waits.
// It panics if d <= 0, leaving the existing interval unchanged.
func (tr *TaskTimer) ResetInterval(d time.Duration) {
	if d <= 0 {
		panic("tasktimer: non-positive interval")
	}
	tr.lock.Lock()
	defer tr.lock.Unlock()
	if tr.isRun {
		tr.tk.Reset(d)
	}
	tr.interval = d
}
