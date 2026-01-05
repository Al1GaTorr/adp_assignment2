package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"assignment2/internal/api"
	"assignment2/internal/queue"
	"assignment2/internal/store"
	"assignment2/internal/worker"
)

func main() {
	taskStore := store.NewTaskStore()
	taskQueue := queue.NewQueue[string](100)

	workerPool := worker.NewPool(taskStore, taskQueue, 3)
	workerPool.Start()

	monitor := worker.NewMonitor(taskStore, 5*time.Second)
	monitor.Start()

	handler := api.NewHandler(taskStore, taskQueue)
	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	go func() {
		log.Println("Server starting on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	monitor.Stop()
	workerPool.Stop()

	log.Println("Server stopped")
}
