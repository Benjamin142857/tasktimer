package tasktimer

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const testTimeout = 3 * time.Second

func newTestTimer(t *testing.T, fn func(), interval time.Duration) *TaskTimer {
	t.Helper()
	tr, err := NewTaskTimer(fn, interval)
	if err != nil {
		t.Fatalf("NewTaskTimer: %v", err)
	}
	return tr
}

func awaitSignal(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(testTimeout):
		t.Fatal("timed out waiting for signal")
	}
}

// Observe cancellation without trying to acquire the lock held by Stop.
func observeCancellation(tr *TaskTimer) <-chan struct{} {
	requested := make(chan struct{})
	tr.lock.Lock()
	cancel := tr.ctxCancel
	tr.ctxCancel = func() {
		cancel()
		close(requested)
	}
	tr.lock.Unlock()
	return requested
}

func TestNewTaskTimerInvalidArguments(t *testing.T) {
	tests := []struct {
		name     string
		fn       func()
		interval time.Duration
		want     string
	}{
		{"nil task", nil, time.Second, "tasktimer: nil task"},
		{"zero interval", func() {}, 0, "tasktimer: non-positive interval"},
		{"negative interval", func() {}, -time.Second, "tasktimer: non-positive interval"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr, err := NewTaskTimer(tt.fn, tt.interval)
			if tr != nil {
				t.Error("invalid constructor arguments returned a non-nil timer")
			}
			if err == nil || err.Error() != tt.want {
				t.Errorf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestNewTaskTimerValidArguments(t *testing.T) {
	for _, interval := range []time.Duration{time.Nanosecond, time.Second, time.Duration(1<<63 - 1)} {
		tr, err := NewTaskTimer(func() {}, interval)
		if err != nil {
			t.Fatalf("valid constructor arguments returned an error: %v", err)
		}
		if tr == nil {
			t.Fatal("constructor returned nil")
		}
		if tr.IsRunning() {
			t.Fatal("new timer is running")
		}
		if got := tr.GetInterval(); got != interval {
			t.Errorf("interval = %v, want %v", got, interval)
		}
	}
}

func TestTaskTimerLifecycle(t *testing.T) {
	var calls int32
	tr := newTestTimer(t, func() { atomic.AddInt32(&calls, 1) }, time.Millisecond)
	t.Cleanup(tr.Stop)
	tr.Stop()
	tr.Run()
	tr.lock.RLock()
	firstTicker := tr.tk
	tr.lock.RUnlock()
	tr.Run()
	tr.lock.RLock()
	sameTicker := tr.tk == firstTicker
	tr.lock.RUnlock()
	if !sameTicker || !tr.IsRunning() {
		t.Fatal("repeated Run changed the active timer")
	}
	tr.Stop()
	tr.Stop()
	if tr.IsRunning() {
		t.Fatal("stopped timer reports running")
	}
	count := atomic.LoadInt32(&calls)
	time.Sleep(10 * time.Millisecond)
	if atomic.LoadInt32(&calls) != count {
		t.Fatal("task executed after Stop returned")
	}
	for i := 0; i < 20; i++ {
		tr.Run()
		if !tr.IsRunning() {
			t.Fatal("restart request was lost")
		}
		tr.Stop()
		if tr.IsRunning() {
			t.Fatal("Stop returned before state cleanup")
		}
	}
}

func TestConcurrentStopsWaitForTask(t *testing.T) {
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	var completed int32
	tr := newTestTimer(t, func() {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
		atomic.StoreInt32(&completed, 1)
	}, time.Millisecond)
	t.Cleanup(func() {
		releaseOnce.Do(func() { close(release) })
		tr.Stop()
	})
	tr.Run()
	awaitSignal(t, entered)
	requested := observeCancellation(tr)
	stopped := make(chan struct{}, 8)
	for i := 0; i < cap(stopped); i++ {
		go func() {
			tr.Stop()
			stopped <- struct{}{}
		}()
	}
	awaitSignal(t, requested)
	select {
	case <-stopped:
		t.Fatal("Stop returned before task completed")
	case <-time.After(10 * time.Millisecond):
	}
	releaseOnce.Do(func() { close(release) })
	for i := 0; i < cap(stopped); i++ {
		awaitSignal(t, stopped)
	}
	if tr.IsRunning() || atomic.LoadInt32(&completed) != 1 {
		t.Fatal("Stop returned without completing shutdown")
	}
}

func TestRunWaitsForStoppingTask(t *testing.T) {
	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	var releaseOnce sync.Once
	var active, overlap int32
	tr := newTestTimer(t, func() {
		if atomic.AddInt32(&active, 1) != 1 {
			atomic.StoreInt32(&overlap, 1)
		}
		defer atomic.AddInt32(&active, -1)
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
	}, time.Millisecond)
	t.Cleanup(func() {
		releaseOnce.Do(func() { close(release) })
		tr.Stop()
	})
	tr.Run()
	awaitSignal(t, entered)
	requested := observeCancellation(tr)
	stopped := make(chan struct{})
	go func() {
		tr.Stop()
		close(stopped)
	}()
	awaitSignal(t, requested)
	started := make(chan struct{})
	go func() {
		tr.Run()
		close(started)
	}()
	select {
	case <-started:
		t.Fatal("Run returned before previous task completed")
	case <-time.After(10 * time.Millisecond):
	}
	releaseOnce.Do(func() { close(release) })
	awaitSignal(t, stopped)
	awaitSignal(t, started)
	if !tr.IsRunning() {
		t.Fatal("restart request was lost")
	}
	tr.Stop()
	if atomic.LoadInt32(&overlap) != 0 {
		t.Fatal("restart caused overlapping tasks")
	}
}

func TestResetInterval(t *testing.T) {
	calls := make(chan struct{}, 1)
	tr := newTestTimer(t, func() {
		select {
		case calls <- struct{}{}:
		default:
		}
	}, time.Hour)
	t.Cleanup(tr.Stop)
	tr.Run()
	tr.ResetInterval(time.Millisecond)
	if tr.GetInterval() != time.Millisecond {
		t.Fatal("running timer did not update interval")
	}
	awaitSignal(t, calls)
	tr.Stop()
	select {
	case <-calls:
	default:
	}
	tr.ResetInterval(time.Hour)
	if tr.GetInterval() != time.Hour {
		t.Fatal("stopped timer did not update interval")
	}
	tr.Run()
	select {
	case <-calls:
		t.Fatal("restart ignored interval set while stopped")
	case <-time.After(10 * time.Millisecond):
	}
	tr.ResetInterval(time.Millisecond)
	awaitSignal(t, calls)
	tr.Stop()
}

func TestResetIntervalInvalidArguments(t *testing.T) {
	for _, running := range []bool{false, true} {
		name := "stopped"
		if running {
			name = "running"
		}
		t.Run(name, func(t *testing.T) {
			tr := newTestTimer(t, func() {}, time.Hour)
			t.Cleanup(tr.Stop)
			if running {
				tr.Run()
			}
			for _, interval := range []time.Duration{0, -time.Second} {
				func() {
					defer func() {
						if got := recover(); got != "tasktimer: non-positive interval" {
							t.Errorf("panic = %v, want non-positive interval panic", got)
						}
					}()
					tr.ResetInterval(interval)
				}()
				if got := tr.GetInterval(); got != time.Hour {
					t.Fatalf("invalid reset changed interval to %v", got)
				}
				if tr.IsRunning() != running {
					t.Fatal("invalid reset changed running state")
				}
			}
			tr.ResetInterval(2 * time.Hour)
			if tr.GetInterval() != 2*time.Hour {
				t.Fatal("valid reset after panic did not update interval")
			}
		})
	}
}

func TestConcurrentControl(t *testing.T) {
	var active, overlap int32
	tr := newTestTimer(t, func() {
		if atomic.AddInt32(&active, 1) != 1 {
			atomic.StoreInt32(&overlap, 1)
		}
		defer atomic.AddInt32(&active, -1)
	}, time.Nanosecond)
	t.Cleanup(tr.Stop)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				tr.Run()
				_ = tr.IsRunning()
				tr.ResetInterval(time.Duration(j+1) * time.Nanosecond)
				_ = tr.GetInterval()
				tr.Stop()
			}
		}()
	}
	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()
	awaitSignal(t, finished)
	tr.Stop()
	if atomic.LoadInt32(&overlap) != 0 || tr.IsRunning() {
		t.Fatal("concurrent control overlapped tasks or failed to stop")
	}
}
