package main

import (
	"fmt"
	"time"

	"github.com/Benjamin142857/tasktimer"
)

func main() {
	timer := tasktimer.NewTaskTimer(func() {
		fmt.Println("running task")
	}, time.Second)
	defer timer.Stop()

	timer.Run()
	time.Sleep(2500 * time.Millisecond)

	timer.ResetInterval(500 * time.Millisecond)
	time.Sleep(1500 * time.Millisecond)

	timer.Stop()
	fmt.Println("stopped:", !timer.IsRunning())

	timer.Run()
	time.Sleep(750 * time.Millisecond)
	timer.Stop()
	fmt.Println("stopped again")
}
