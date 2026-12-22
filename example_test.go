package tasktimer_test

import (
	"fmt"
	"time"

	"github.com/Benjamin142857/tasktimer"
)

func ExampleNewTaskTimer() {
	timer, err := tasktimer.NewTaskTimer(func() {
		// Perform periodic work here.
	}, time.Hour)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer timer.Stop()

	fmt.Println("running:", timer.IsRunning())
	timer.Run()
	fmt.Println("running:", timer.IsRunning())

	timer.ResetInterval(2 * time.Hour)
	fmt.Println("interval:", timer.GetInterval())

	timer.Stop()
	fmt.Println("running:", timer.IsRunning())

	// Output:
	// running: false
	// running: true
	// interval: 2h0m0s
	// running: false
}
