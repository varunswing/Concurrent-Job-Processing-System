package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/mmt12368/concurrent-job-processing-system/internal/job"
	"github.com/mmt12368/concurrent-job-processing-system/pkg/jobmanager"
)

func main() {
	log.Println("Job Processing System - Example Usage")
	log.Println("======================================")

	// Create job manager with custom configuration
	config := jobmanager.DefaultConfig()
	config.WorkerCount = 3       // Use 3 workers for this example
	config.QueueSize = 10         // Smaller queue for demonstration
	config.EnableMetrics = false  // Disable metrics for this example

	manager := jobmanager.New(config)

	// Start the job manager
	if err := manager.Start(); err != nil {
		log.Fatalf("Failed to start job manager: %v", err)
	}
	log.Println("Job manager started")

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Handle shutdown in a goroutine
	go func() {
		<-shutdown
		log.Println("\nReceived interrupt signal. Shutting down...")
		cancel()
	}()

	// Run examples
	runExamples(ctx, manager)

	// Wait a bit for jobs to complete
	log.Println("\nWaiting for jobs to complete...")
	time.Sleep(5 * time.Second)

	// Print statistics
	printStats(manager)

	// Graceful shutdown
	log.Println("\nShutting down job manager...")
	if err := manager.StopWithTimeout(10 * time.Second); err != nil {
		log.Printf("Shutdown error: %v", err)
	}

	log.Println("Example completed successfully!")
}

func runExamples(ctx context.Context, manager *jobmanager.Manager) {
	log.Println("\n--- Example 1: Email Jobs ---")
	runEmailExamples(ctx, manager)

	log.Println("\n--- Example 2: Image Jobs ---")
	runImageExamples(ctx, manager)

	log.Println("\n--- Example 3: Report Jobs ---")
	runReportExamples(ctx, manager)
}

func runEmailExamples(ctx context.Context, manager *jobmanager.Manager) {
	// Create email jobs
	smtpConfig := map[string]string{
		"host": "localhost",
		"port": "1025", // MailHog or similar SMTP server
		"user": "",
		"pass": "",
	}

	emails := []struct {
		to      []string
		subject string
		body    string
	}{
		{
			to:      []string{"user1@example.com"},
			subject: "Welcome!",
			body:    "Welcome to our job processing system!",
		},
		{
			to:      []string{"user2@example.com", "user3@example.com"},
			subject: "System Notification",
			body:    "This is an automated notification from the job processing system.",
		},
	}

	for i, email := range emails {
		emailJob := job.NewEmailJob(
			"noreply@example.com",
			email.to,
			email.subject,
			email.body,
			smtpConfig,
		)

		if err := manager.Submit(emailJob); err != nil {
			log.Printf("Failed to submit email job %d: %v", i+1, err)
		} else {
			log.Printf("Submitted email job %d: %s", i+1, emailJob.ID())
		}
	}
}

func runImageExamples(ctx context.Context, manager *jobmanager.Manager) {
	// Create output directory
	outputDir := "output/images"
	os.MkdirAll(outputDir, 0755)

	// Create a test image if it doesn't exist
	testImagePath := filepath.Join("testdata", "test_image.jpg")
	if _, err := os.Stat(testImagePath); os.IsNotExist(err) {
		log.Printf("Test image not found at %s. Skipping image examples.", testImagePath)
		log.Println("To run image examples, place a test image at testdata/test_image.jpg")
		return
	}

	operations := []struct {
		op     job.ImageOperation
		params map[string]interface{}
		output string
	}{
		{
			op:     job.OpResize,
			params: map[string]interface{}{"width": 800, "height": 600},
			output: filepath.Join(outputDir, "resized.jpg"),
		},
		{
			op:     job.OpGrayscale,
			params: map[string]interface{}{},
			output: filepath.Join(outputDir, "grayscale.jpg"),
		},
		{
			op:     job.OpBlur,
			params: map[string]interface{}{},
			output: filepath.Join(outputDir, "blurred.jpg"),
		},
	}

	for i, operation := range operations {
		imageJob := job.NewImageJob(
			testImagePath,
			operation.output,
			operation.op,
			operation.params,
		)

		if err := manager.Submit(imageJob); err != nil {
			log.Printf("Failed to submit image job %d (%s): %v", i+1, operation.op, err)
		} else {
			log.Printf("Submitted image job %d (%s): %s", i+1, operation.op, imageJob.ID())
		}
	}
}

func runReportExamples(ctx context.Context, manager *jobmanager.Manager) {
	// Create output directory
	outputDir := "output/reports"
	os.MkdirAll(outputDir, 0755)

	// Sample data
	headers := []string{"ID", "Name", "Email", "Status", "Date"}
	data := [][]string{
		{"1", "John Doe", "john@example.com", "Active", "2024-01-15"},
		{"2", "Jane Smith", "jane@example.com", "Active", "2024-01-16"},
		{"3", "Bob Johnson", "bob@example.com", "Inactive", "2024-01-17"},
		{"4", "Alice Williams", "alice@example.com", "Active", "2024-01-18"},
		{"5", "Charlie Brown", "charlie@example.com", "Pending", "2024-01-19"},
	}

	reports := []struct {
		title  string
		format job.ReportFormat
		output string
	}{
		{
			title:  "User Report - CSV",
			format: job.FormatCSV,
			output: filepath.Join(outputDir, "users.csv"),
		},
		{
			title:  "User Report - PDF",
			format: job.FormatPDF,
			output: filepath.Join(outputDir, "users.pdf"),
		},
	}

	for i, report := range reports {
		reportJob := job.NewReportJob(
			report.title,
			headers,
			data,
			report.output,
			report.format,
		)

		// Add metadata for PDF
		if report.format == job.FormatPDF {
			reportJob.Metadata = map[string]string{
				"Generated By": "Job Processing System",
				"Total Records": fmt.Sprintf("%d", len(data)),
			}
		}

		if err := manager.Submit(reportJob); err != nil {
			log.Printf("Failed to submit report job %d (%s): %v", i+1, report.format, err)
		} else {
			log.Printf("Submitted report job %d (%s): %s", i+1, report.format, reportJob.ID())
		}
	}
}

func printStats(manager *jobmanager.Manager) {
	stats := manager.GetStats()
	
	log.Println("\n=== Job Processing Statistics ===")
	log.Printf("Total Jobs:     %d", stats.TotalJobs)
	log.Printf("Completed:      %d", stats.CompletedJobs)
	log.Printf("Failed:         %d", stats.FailedJobs)
	log.Printf("Pending:        %d", stats.PendingJobs)
	log.Printf("Queue Length:   %d", stats.QueueLength)
	log.Printf("Worker Count:   %d", stats.WorkerCount)
	log.Println("================================")

	// Print individual job results
	results := manager.GetAllResults()
	if len(results) > 0 {
		log.Println("\n=== Job Results ===")
		for _, result := range results {
			status := result.Status
			statusEmoji := "⏳"
			switch status {
			case job.StatusCompleted:
				statusEmoji = "✅"
			case job.StatusFailed:
				statusEmoji = "❌"
			}
			
			log.Printf("%s Job %s (%s): %s", statusEmoji, result.JobID[:8], result.JobType, status)
			if result.Error != "" {
				log.Printf("   Error: %s", result.Error)
			}
			if result.Duration > 0 {
				log.Printf("   Duration: %.2fs", result.Duration)
			}
		}
		log.Println("===================")
	}
}

