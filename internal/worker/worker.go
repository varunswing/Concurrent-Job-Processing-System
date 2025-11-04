package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mmt12368/concurrent-job-processing-system/internal/job"
)

// Worker represents a worker that processes jobs from a channel.
// Each worker runs in its own goroutine and processes jobs sequentially.
type Worker struct {
	ID         int
	jobChannel <-chan job.Job
	resultChan chan<- job.Result
	quit       chan bool
	wg         *sync.WaitGroup
	logger     *log.Logger
}

// NewWorker creates a new worker with the given ID and channels.
func NewWorker(id int, jobChannel <-chan job.Job, resultChan chan<- job.Result, wg *sync.WaitGroup) *Worker {
	return &Worker{
		ID:         id,
		jobChannel: jobChannel,
		resultChan: resultChan,
		quit:       make(chan bool),
		wg:         wg,
		logger:     log.New(log.Writer(), fmt.Sprintf("[Worker-%d] ", id), log.LstdFlags),
	}
}

// Start begins processing jobs. This should be called in a goroutine.
func (w *Worker) Start(ctx context.Context) {
	defer w.wg.Done()
	w.logger.Println("Starting worker")

	for {
		select {
		case <-ctx.Done():
			// Context cancelled, gracefully shutdown
			w.logger.Println("Context cancelled, shutting down")
			return

		case <-w.quit:
			// Explicit stop signal
			w.logger.Println("Received quit signal, shutting down")
			return

		case j, ok := <-w.jobChannel:
			if !ok {
				// Channel closed, no more jobs
				w.logger.Println("Job channel closed, shutting down")
				return
			}

			// Process the job
			w.logger.Printf("Received job: %s (type: %s)", j.ID(), j.Type())
			result := w.processJob(ctx, j)
			
			// Send result if channel is available
			select {
			case w.resultChan <- result:
				w.logger.Printf("Job %s completed with status: %s", j.ID(), result.Status)
			case <-ctx.Done():
				w.logger.Println("Context cancelled while sending result")
				return
			}
		}
	}
}

// processJob executes a single job and returns the result.
func (w *Worker) processJob(ctx context.Context, j job.Job) job.Result {
	startTime := time.Now()
	
	result := job.Result{
		JobID:     j.ID(),
		JobType:   j.Type(),
		Status:    job.StatusRunning,
		StartedAt: startTime,
	}

	// Execute the job
	err := j.Execute(ctx)
	finishTime := time.Now()
	duration := finishTime.Sub(startTime).Seconds()

	result.FinishedAt = finishTime
	result.Duration = duration

	if err != nil {
		result.Status = job.StatusFailed
		result.Error = err.Error()
		w.logger.Printf("Job %s failed: %v (duration: %.2fs)", j.ID(), err, duration)
	} else {
		result.Status = job.StatusCompleted
		w.logger.Printf("Job %s succeeded (duration: %.2fs)", j.ID(), duration)
	}

	return result
}

// Stop signals the worker to stop processing jobs.
func (w *Worker) Stop() {
	w.logger.Println("Stop signal sent")
	close(w.quit)
}

