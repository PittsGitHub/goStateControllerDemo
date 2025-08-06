package main

import (
	"time"
)

func main() {
	stateCh := make(chan bool)
	go StartNodeLifecycleWatcher(stateCh)

	// Simulate state changes
	stateCh <- true // active
	time.Sleep(7 * time.Second)

	stateCh <- false // inactive
	time.Sleep(7 * time.Second)

	stateCh <- true // active again
	time.Sleep(7 * time.Second)
}
