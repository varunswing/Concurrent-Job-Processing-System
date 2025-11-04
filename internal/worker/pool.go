package worker

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mmt12368/concurrent-job-processing-system/internal/job"
)

// Pool manages a pool of workers that process jobs concurrently.
type Pool struct {
	workers      []*Worker
	jobChannel   chan job.Job
	resultChan   chan job.Result
	wg           sync.WaitGroup
	ctx          context.Context
	cancel       context.CancelFunc
	workerCount  int
	queueSize    int
	logger       *log.Logger
	resultsMutex sync.Mutex
	results      map[string]job.Result
	metricsCallback func(job.Result) // Callback for metrics collection
}

// Config holds configuration for the worker pool.
type Config struct {
	WorkerCount     int           // Number of workers in the pool
	QueueSize       int           // Size of the job queue buffer
	MetricsCallback func(job.Result) // Optional callback for metrics
}

// DefaultConfig returns a default pool configuration.
func DefaultConfig() Config {
	return Config{
		WorkerCount: 5,
		QueueSize:   100,
	}
}

// NewPool creates a new worker pool with the given configuration.
func NewPool(config Config) *Pool {
	if config.WorkerCount <= 0 {
		config.WorkerCount = 5
	}
	if config.QueueSize <= 0 {
		config.QueueSize = 100
	}

	ctx, cancel := context.WithCancel(context.Background())

	pool := &Pool{
		workers:         make([]*Worker, 0, config.WorkerCount),
		jobChannel:      make(chan job.Job, config.QueueSize),
		resultChan:      make(chan job.Result, config.QueueSize),
		ctx:             ctx,
		cancel:          cancel,
		workerCount:     config.WorkerCount,
		queueSize:       config.QueueSize,
		logger:          log.New(log.Writer(), "[Pool] ", log.LstdFlags),
		results:         make(map[string]job.Result),
		metricsCallback: config.MetricsCallback,
	}

	return pool
}

// Start initializes and starts all workers in the pool.
func (p *Pool) Start() {
	p.logger.Printf("Starting pool with %d workers and queue size %d", p.workerCount, p.queueSize)

	// Start workers
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		worker := NewWorker(i+1, p.jobChannel, p.resultChan, &p.wg)
		p.workers = append(p.workers, worker)
		go worker.Start(p.ctx)
	}

	// Start result collector
	go p.collectResults()

	p.logger.Println("Pool started successfully")
}

// Submit adds a job to the queue for processing.
// It returns an error if the queue is full or the pool is shutting down.
func (p *Pool) Submit(j job.Job) error {
	select {
	case <-p.ctx.Done():
		return fmt.Errorf("pool is shutting down")
	case p.jobChannel <- j:
		p.logger.Printf("Job %s (%s) submitted to queue", j.ID(), j.Type())
		
		// Store initial result
		p.resultsMutex.Lock()
		p.results[j.ID()] = job.Result{
			JobID:   j.ID(),
			JobType: j.Type(),
			Status:  job.StatusPending,
		}
		p.resultsMutex.Unlock()
		
		return nil
	default:
		return fmt.Errorf("job queue is full")
	}
}

// SubmitWithTimeout submits a job with a timeout.
func (p *Pool) SubmitWithTimeout(j job.Job, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(p.ctx, timeout)
	defer cancel()

	select {
	case <-ctx.Done():
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("timeout submitting job")
		}
		return fmt.Errorf("pool is shutting down")
	case p.jobChannel <- j:
		p.logger.Printf("Job %s (%s) submitted to queue", j.ID(), j.Type())
		
		// Store initial result
		p.resultsMutex.Lock()
		p.results[j.ID()] = job.Result{
			JobID:   j.ID(),
			JobType: j.Type(),
			Status:  job.StatusPending,
		}
		p.resultsMutex.Unlock()
		
		return nil
	}
}

// GetResult retrieves the result for a specific job ID.
func (p *Pool) GetResult(jobID string) (job.Result, bool) {
	p.resultsMutex.Lock()
	defer p.resultsMutex.Unlock()
	result, exists := p.results[jobID]
	return result, exists
}

// GetAllResults returns all job results.
func (p *Pool) GetAllResults() map[string]job.Result {
	p.resultsMutex.Lock()
	defer p.resultsMutex.Unlock()
	
	// Return a copy to prevent concurrent map access
	resultsCopy := make(map[string]job.Result, len(p.results))
	for k, v := range p.results {
		resultsCopy[k] = v
	}
	return resultsCopy
}

// collectResults runs in a goroutine and collects job results.
func (p *Pool) collectResults() {
	for {
		select {
		case <-p.ctx.Done():
			p.logger.Println("Result collector shutting down")
			return
		case result := <-p.resultChan:
			p.resultsMutex.Lock()
			p.results[result.JobID] = result
			p.resultsMutex.Unlock()

			// Call metrics callback if configured
			if p.metricsCallback != nil {
				p.metricsCallback(result)
			}

			p.logger.Printf("Result collected for job %s: %s", result.JobID, result.Status)
		}
	}
}

// Stop gracefully shuts down the pool.
// It stops accepting new jobs and waits for all workers to finish.
func (p *Pool) Stop() {
	p.logger.Println("Stopping pool...")
	close(p.jobChannel)
	p.wg.Wait()
	p.cancel()
	close(p.resultChan)
	p.logger.Println("Pool stopped")
}

// StopWithTimeout gracefully shuts down the pool with a timeout.
// If the timeout is reached, it forces shutdown.
func (p *Pool) StopWithTimeout(timeout time.Duration) error {
	p.logger.Printf("Stopping pool with timeout: %v", timeout)
	
	done := make(chan struct{})
	go func() {
		p.Stop()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-time.After(timeout):
		p.cancel() // Force cancel
		return fmt.Errorf("shutdown timeout reached, forced stop")
	}
}

// QueueLength returns the current number of jobs in the queue.
func (p *Pool) QueueLength() int {
	return len(p.jobChannel)
}

// IsRunning returns whether the pool is currently running.
func (p *Pool) IsRunning() bool {
	select {
	case <-p.ctx.Done():
		return false
	default:
		return true
	}
}

// Stats returns statistics about the pool.
type Stats struct {
	WorkerCount  int `json:"worker_count"`
	QueueSize    int `json:"queue_size"`
	QueueLength  int `json:"queue_length"`
	TotalJobs    int `json:"total_jobs"`
	CompletedJobs int `json:"completed_jobs"`
	FailedJobs   int `json:"failed_jobs"`
	PendingJobs  int `json:"pending_jobs"`
}

// GetStats returns current statistics about the pool.
func (p *Pool) GetStats() Stats {
	p.resultsMutex.Lock()
	defer p.resultsMutex.Unlock()

	stats := Stats{
		WorkerCount: p.workerCount,
		QueueSize:   p.queueSize,
		QueueLength: len(p.jobChannel),
		TotalJobs:   len(p.results),
	}

	for _, result := range p.results {
		switch result.Status {
		case job.StatusCompleted:
			stats.CompletedJobs++
		case job.StatusFailed:
			stats.FailedJobs++
		case job.StatusPending, job.StatusRunning:
			stats.PendingJobs++
		}
	}

	return stats
}

