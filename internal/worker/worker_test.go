package worker

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/mmt12368/concurrent-job-processing-system/internal/job"
)

// mockJob is a test implementation of the Job interface
type mockJob struct {
	id        string
	jobType   string
	createdAt time.Time
	duration  time.Duration
	shouldFail bool
}

func (m *mockJob) Execute(ctx context.Context) error {
	select {
	case <-time.After(m.duration):
		if m.shouldFail {
			return ctx.Err()
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *mockJob) ID() string              { return m.id }
func (m *mockJob) Type() string            { return m.jobType }
func (m *mockJob) CreatedAt() time.Time    { return m.createdAt }

func TestWorkerProcessJob(t *testing.T) {
	jobChan := make(chan job.Job, 1)
	resultChan := make(chan job.Result, 1)
	var wg sync.WaitGroup

	wg.Add(1)
	worker := NewWorker(1, jobChan, resultChan, &wg)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Start worker
	go worker.Start(ctx)

	// Submit a job
	testJob := &mockJob{
		id:         "test-1",
		jobType:    "mock",
		createdAt:  time.Now(),
		duration:   50 * time.Millisecond,
		shouldFail: false,
	}

	jobChan <- testJob
	close(jobChan)

	// Wait for result
	result := <-resultChan

	if result.JobID != testJob.ID() {
		t.Errorf("Expected job ID %s, got %s", testJob.ID(), result.JobID)
	}

	if result.Status != job.StatusCompleted {
		t.Errorf("Expected status %s, got %s", job.StatusCompleted, result.Status)
	}

	wg.Wait()
}

func TestPoolBasicOperations(t *testing.T) {
	config := Config{
		WorkerCount: 2,
		QueueSize:   10,
	}

	pool := NewPool(config)
	pool.Start()

	// Submit jobs
	jobs := []*mockJob{
		{id: "job-1", jobType: "mock", createdAt: time.Now(), duration: 10 * time.Millisecond},
		{id: "job-2", jobType: "mock", createdAt: time.Now(), duration: 10 * time.Millisecond},
		{id: "job-3", jobType: "mock", createdAt: time.Now(), duration: 10 * time.Millisecond},
	}

	for _, j := range jobs {
		if err := pool.Submit(j); err != nil {
			t.Errorf("Failed to submit job %s: %v", j.ID(), err)
		}
	}

	// Wait for jobs to complete
	time.Sleep(200 * time.Millisecond)

	// Check results
	for _, j := range jobs {
		result, found := pool.GetResult(j.ID())
		if !found {
			t.Errorf("Result for job %s not found", j.ID())
			continue
		}

		if result.Status != job.StatusCompleted {
			t.Errorf("Expected job %s to be completed, got %s", j.ID(), result.Status)
		}
	}

	// Shutdown
	if err := pool.StopWithTimeout(2 * time.Second); err != nil {
		t.Errorf("Failed to stop pool: %v", err)
	}
}

func TestPoolConcurrency(t *testing.T) {
	config := Config{
		WorkerCount: 5,
		QueueSize:   50,
	}

	pool := NewPool(config)
	pool.Start()

	numJobs := 20
	jobs := make([]*mockJob, numJobs)

	// Submit multiple jobs concurrently
	for i := 0; i < numJobs; i++ {
		jobs[i] = &mockJob{
			id:        string(rune('A' + i)),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  20 * time.Millisecond,
		}
	}

	for _, j := range jobs {
		if err := pool.Submit(j); err != nil {
			t.Errorf("Failed to submit job %s: %v", j.ID(), err)
		}
	}

	// Wait for all jobs to complete
	time.Sleep(500 * time.Millisecond)

	stats := pool.GetStats()
	if stats.CompletedJobs != numJobs {
		t.Errorf("Expected %d completed jobs, got %d", numJobs, stats.CompletedJobs)
	}

	pool.Stop()
}

func TestPoolQueueFull(t *testing.T) {
	config := Config{
		WorkerCount: 1,
		QueueSize:   2,
	}

	pool := NewPool(config)
	pool.Start()

	// Fill the queue
	for i := 0; i < 2; i++ {
		j := &mockJob{
			id:        string(rune('A' + i)),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  100 * time.Millisecond,
		}
		if err := pool.Submit(j); err != nil {
			t.Errorf("Failed to submit job %d: %v", i, err)
		}
	}

	// Try to submit when queue is full
	j := &mockJob{
		id:        "overflow",
		jobType:   "mock",
		createdAt: time.Now(),
		duration:  10 * time.Millisecond,
	}

	err := pool.Submit(j)
	if err == nil {
		t.Error("Expected error when submitting to full queue, got nil")
	}

	pool.Stop()
}

func TestPoolGracefulShutdown(t *testing.T) {
	config := Config{
		WorkerCount: 2,
		QueueSize:   10,
	}

	pool := NewPool(config)
	pool.Start()

	// Submit jobs
	for i := 0; i < 5; i++ {
		j := &mockJob{
			id:        string(rune('A' + i)),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  50 * time.Millisecond,
		}
		pool.Submit(j)
	}

	// Immediately request shutdown
	err := pool.StopWithTimeout(2 * time.Second)
	if err != nil {
		t.Errorf("Shutdown failed: %v", err)
	}

	// Verify pool is no longer running
	if pool.IsRunning() {
		t.Error("Expected pool to be stopped")
	}
}

func TestPoolStats(t *testing.T) {
	config := Config{
		WorkerCount: 3,
		QueueSize:   15,
	}

	pool := NewPool(config)
	pool.Start()

	// Submit mix of successful and failing jobs
	for i := 0; i < 10; i++ {
		j := &mockJob{
			id:         string(rune('A' + i)),
			jobType:    "mock",
			createdAt:  time.Now(),
			duration:   20 * time.Millisecond,
			shouldFail: i%3 == 0, // Every 3rd job fails
		}
		pool.Submit(j)
	}

	// Wait for processing
	time.Sleep(300 * time.Millisecond)

	stats := pool.GetStats()

	if stats.WorkerCount != 3 {
		t.Errorf("Expected worker count 3, got %d", stats.WorkerCount)
	}

	if stats.TotalJobs != 10 {
		t.Errorf("Expected 10 total jobs, got %d", stats.TotalJobs)
	}

	if stats.FailedJobs == 0 {
		t.Error("Expected some failed jobs")
	}

	if stats.CompletedJobs == 0 {
		t.Error("Expected some completed jobs")
	}

	pool.Stop()
}

func BenchmarkPoolThroughput(b *testing.B) {
	config := Config{
		WorkerCount: 10,
		QueueSize:   1000,
	}

	pool := NewPool(config)
	pool.Start()
	defer pool.Stop()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		j := &mockJob{
			id:        string(rune(i % 26 + 'A')),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  1 * time.Millisecond,
		}
		pool.Submit(j)
	}

	// Wait for all jobs to complete
	for {
		stats := pool.GetStats()
		if stats.CompletedJobs+stats.FailedJobs >= b.N {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
}

