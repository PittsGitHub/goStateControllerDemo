package main

import (
	"context"
	"log"
	"time"
)

// StartNodeLifecycleWatcher listens for state changes (active/inactive) and
// starts the appropriate context-driven logic. Only one state is active at a time.
func StartNodeLifecycleWatcher(stateCh <-chan bool) {
	var cancel context.CancelFunc // holds the cancel func for the current state context

	for isActive := range stateCh {
		if cancel != nil {
			cancel() // cancel the previous state context (kills all associated goroutines)
		}

		// Create a new context for the new state
		ctx, newCancel := context.WithCancel(context.Background())
		cancel = newCancel

		if isActive {
			go runActiveContext(ctx) // starts all active-mode jobs
		} else {
			go runInactiveContext(ctx) // runs idle/inactive behavior
		}
	}

	// Cleanup the last context if channel is closed and loop exits
	if cancel != nil {
		cancel()
	}
}

// runActiveContext starts all background jobs associated with the "active" state
// and blocks until the context is cancelled.
func runActiveContext(ctx context.Context) {
	log.Println("Node is now ACTIVE...")

	go childJob(ctx, "Heartbeat Pinger")
	go childJob(ctx, "Scheduled Sync")
	go childJob(ctx, "Metrics Logger")

	<-ctx.Done() // wait here until context is cancelled
}

// runInactiveContext logs that the node is inactive and blocks until the context is cancelled.
// No jobs are running in this mode.
func runInactiveContext(ctx context.Context) {
	log.Println("Node is INACTIVE")
	<-ctx.Done() // wait here until context is cancelled
}

func childJob(ctx context.Context, name string) {
	log.Printf("🚀 Running job: %s\n", name)

	// simulate doing some work...
	time.Sleep(1 * time.Second)

	log.Printf("✅ Job complete: %s\n", name)

	// Optional: block on context if you want to keep the goroutine alive
	<-ctx.Done()
	log.Printf("🛑 Shutting down job: %s\n", name)
}
