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

	timer.Stop()
	fmt.Println("stopped:", !timer.IsRunning())

	timer.Run()
	time.Sleep(750 * time.Millisecond)
	timer.Stop()
	fmt.Println("stopped again")
}
