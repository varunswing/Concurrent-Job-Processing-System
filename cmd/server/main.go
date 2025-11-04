package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mmt12368/concurrent-job-processing-system/api"
	"github.com/mmt12368/concurrent-job-processing-system/pkg/jobmanager"
)

func main() {
	log.Println("Starting Job Processing Server...")

	// Create job manager with configuration
	config := jobmanager.DefaultConfig()
	config.WorkerCount = 10      // Use 10 workers
	config.QueueSize = 200        // Queue can hold 200 jobs
	config.EnableMetrics = true   // Enable Prometheus metrics

	manager := jobmanager.New(config)

	// Start the job manager
	if err := manager.Start(); err != nil {
		log.Fatalf("Failed to start job manager: %v", err)
	}
	log.Println("Job manager started successfully")

	// Create API server
	serverConfig := api.DefaultServerConfig()
	serverConfig.Address = ":8080"
	serverConfig.Timeout = 30 * time.Second

	server := api.NewServer(manager, serverConfig)

	// Create HTTP server for graceful shutdown
	httpServer := &http.Server{
		Addr:         serverConfig.Address,
		Handler:      server.Router(),
		ReadTimeout:  serverConfig.Timeout,
		WriteTimeout: serverConfig.Timeout,
	}

	// Channel to listen for errors coming from the listener.
	serverErrors := make(chan error, 1)

	// Start the HTTP server in a goroutine
	go func() {
		log.Printf("API server listening on %s", serverConfig.Address)
		log.Println("Available endpoints:")
		log.Println("  POST   /api/jobs      - Submit a new job")
		log.Println("  GET    /api/jobs/{id} - Get job status")
		log.Println("  GET    /api/jobs      - List all jobs")
		log.Println("  GET    /api/health    - Health check")
		log.Println("  GET    /api/stats     - Get statistics")
		log.Println("  GET    /metrics       - Prometheus metrics")
		
		serverErrors <- httpServer.ListenAndServe()
	}()

	// Setup graceful shutdown
	// Create a channel to listen for interrupt signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	// Block until we receive a signal or server error
	select {
	case err := <-serverErrors:
		log.Fatalf("Server error: %v", err)

	case sig := <-shutdown:
		log.Printf("Received signal: %v. Starting graceful shutdown...", sig)

		// Create context with timeout for shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		// Attempt graceful shutdown of HTTP server
		log.Println("Shutting down HTTP server...")
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("HTTP server shutdown error: %v", err)
			httpServer.Close()
		}

		// Shutdown job manager
		log.Println("Shutting down job manager...")
		if err := manager.StopWithTimeout(20 * time.Second); err != nil {
			log.Printf("Job manager shutdown error: %v", err)
		}

		log.Println("Server stopped gracefully")
	}
}

