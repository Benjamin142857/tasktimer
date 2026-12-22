package tasktimer

import (
	"fmt"
	"testing"
	"time"
)

func TaskFunc() {
	now := time.Now()
	fmt.Println("[", now.Format("15:04:05"), "] doing something")
}

// TestTaskTimer1
// 测试定时器任务管理器的启动, 重置周期, 终止
func TestTaskTimer1(t *testing.T) {
	// init timer
	tr := NewTaskTimer(TaskFunc, 1*time.Second)
	fmt.Println("running: ", tr.IsRunning())

	// run timer
	fmt.Println("run timer")
	tr.Run()
	fmt.Println("running: ", tr.IsRunning())

	// reset timer interval (1s -> 2s)
	time.Sleep(5 * time.Second)
	tr.ResetInterval(2 * time.Second)
	fmt.Println("Reset interval 1s -> 2s")
	time.Sleep(9 * time.Second)

	// stop timer
	fmt.Println("stop timer")
	tr.Stop()
	time.Sleep(1 * time.Millisecond)
	fmt.Println("running: ", tr.IsRunning())

	// end
	time.Sleep(10 * time.Second)
}
