package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Create a context that is cancelled when an OS
	// termination signal is received.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	log.Println("GoMonitor worker starting...")

	<-ctx.Done()

	log.Println("Shutdown signal received.")

	// Perform cleanup before exiting.
	log.Println("GoMonitor worker stopped.")
}
