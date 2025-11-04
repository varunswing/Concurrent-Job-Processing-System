package jobmanager

import (
	"context"
	"testing"
	"time"
)

// mockJob for testing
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

func (m *mockJob) ID() string           { return m.id }
func (m *mockJob) Type() string         { return m.jobType }
func (m *mockJob) CreatedAt() time.Time { return m.createdAt }

func TestManagerStartStop(t *testing.T) {
	config := DefaultConfig()
	config.WorkerCount = 2
	config.QueueSize = 10
	config.EnableMetrics = false

	manager := New(config)

	// Test start
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}

	if !manager.IsRunning() {
		t.Error("Expected manager to be running")
	}

	// Test duplicate start
	if err := manager.Start(); err == nil {
		t.Error("Expected error on duplicate start")
	}

	// Test stop
	if err := manager.Stop(); err != nil {
		t.Errorf("Failed to stop manager: %v", err)
	}

	if manager.IsRunning() {
		t.Error("Expected manager to be stopped")
	}
}

func TestManagerSubmitJob(t *testing.T) {
	config := DefaultConfig()
	config.WorkerCount = 2
	config.QueueSize = 10
	config.EnableMetrics = false

	manager := New(config)
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}
	defer manager.Stop()

	job := &mockJob{
		id:        "test-job-1",
		jobType:   "mock",
		createdAt: time.Now(),
		duration:  50 * time.Millisecond,
	}

	// Submit job
	if err := manager.Submit(job); err != nil {
		t.Fatalf("Failed to submit job: %v", err)
	}

	// Wait for processing
	time.Sleep(200 * time.Millisecond)

	// Check result
	result, err := manager.GetJobResult(job.ID())
	if err != nil {
		t.Fatalf("Failed to get job result: %v", err)
	}

	if result.JobID != job.ID() {
		t.Errorf("Expected job ID %s, got %s", job.ID(), result.JobID)
	}
}

func TestManagerSubmitBeforeStart(t *testing.T) {
	config := DefaultConfig()
	manager := New(config)

	job := &mockJob{
		id:        "test-job",
		jobType:   "mock",
		createdAt: time.Now(),
		duration:  10 * time.Millisecond,
	}

	err := manager.Submit(job)
	if err == nil {
		t.Error("Expected error when submitting before start")
	}
}

func TestManagerMultipleJobs(t *testing.T) {
	config := DefaultConfig()
	config.WorkerCount = 3
	config.QueueSize = 20
	config.EnableMetrics = false

	manager := New(config)
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}
	defer manager.Stop()

	numJobs := 10
	jobs := make([]*mockJob, numJobs)

	// Submit multiple jobs
	for i := 0; i < numJobs; i++ {
		jobs[i] = &mockJob{
			id:        string(rune('A' + i)),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  20 * time.Millisecond,
		}

		if err := manager.Submit(jobs[i]); err != nil {
			t.Errorf("Failed to submit job %d: %v", i, err)
		}
	}

	// Wait for all jobs to complete
	time.Sleep(500 * time.Millisecond)

	// Check stats
	stats := manager.GetStats()
	if stats.TotalJobs != numJobs {
		t.Errorf("Expected %d total jobs, got %d", numJobs, stats.TotalJobs)
	}

	// Check all results
	results := manager.GetAllResults()
	if len(results) != numJobs {
		t.Errorf("Expected %d results, got %d", numJobs, len(results))
	}
}

func TestManagerGetNonExistentJob(t *testing.T) {
	config := DefaultConfig()
	config.EnableMetrics = false

	manager := New(config)
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}
	defer manager.Stop()

	_, err := manager.GetJobResult("non-existent")
	if err == nil {
		t.Error("Expected error for non-existent job")
	}
}

func TestManagerGracefulShutdown(t *testing.T) {
	config := DefaultConfig()
	config.WorkerCount = 2
	config.QueueSize = 10
	config.EnableMetrics = false

	manager := New(config)
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}

	// Submit jobs
	for i := 0; i < 5; i++ {
		job := &mockJob{
			id:        string(rune('A' + i)),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  100 * time.Millisecond,
		}
		manager.Submit(job)
	}

	// Request shutdown with timeout
	err := manager.StopWithTimeout(3 * time.Second)
	if err != nil {
		t.Errorf("Graceful shutdown failed: %v", err)
	}

	if manager.IsRunning() {
		t.Error("Expected manager to be stopped")
	}
}

func TestManagerSubmitWithTimeout(t *testing.T) {
	config := DefaultConfig()
	config.WorkerCount = 1
	config.QueueSize = 2
	config.EnableMetrics = false

	manager := New(config)
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}
	defer manager.Stop()

	// Fill the queue
	for i := 0; i < 2; i++ {
		job := &mockJob{
			id:        string(rune('A' + i)),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  200 * time.Millisecond,
		}
		if err := manager.Submit(job); err != nil {
			t.Errorf("Failed to submit job %d: %v", i, err)
		}
	}

	// Try to submit with very short timeout (should fail)
	job := &mockJob{
		id:        "timeout-job",
		jobType:   "mock",
		createdAt: time.Now(),
		duration:  10 * time.Millisecond,
	}

	err := manager.SubmitWithTimeout(job, 1*time.Millisecond)
	if err == nil {
		t.Error("Expected timeout error")
	}
}

func TestManagerStats(t *testing.T) {
	config := DefaultConfig()
	config.WorkerCount = 3
	config.QueueSize = 15
	config.EnableMetrics = false

	manager := New(config)
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}
	defer manager.Stop()

	// Submit jobs
	for i := 0; i < 5; i++ {
		job := &mockJob{
			id:        string(rune('A' + i)),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  50 * time.Millisecond,
		}
		manager.Submit(job)
	}

	// Wait for processing
	time.Sleep(300 * time.Millisecond)

	stats := manager.GetStats()

	if stats.WorkerCount != 3 {
		t.Errorf("Expected worker count 3, got %d", stats.WorkerCount)
	}

	if stats.QueueSize != 15 {
		t.Errorf("Expected queue size 15, got %d", stats.QueueSize)
	}

	if stats.TotalJobs != 5 {
		t.Errorf("Expected 5 total jobs, got %d", stats.TotalJobs)
	}
}

func BenchmarkManagerThroughput(b *testing.B) {
	config := DefaultConfig()
	config.WorkerCount = 10
	config.QueueSize = 1000
	config.EnableMetrics = false

	manager := New(config)
	manager.Start()
	defer manager.Stop()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		job := &mockJob{
			id:        string(rune(i % 26 + 'A')),
			jobType:   "mock",
			createdAt: time.Now(),
			duration:  1 * time.Millisecond,
		}
		manager.Submit(job)
	}

	// Wait for completion
	for {
		stats := manager.GetStats()
		if stats.CompletedJobs+stats.FailedJobs >= b.N {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
}

