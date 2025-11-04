package jobmanager

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/mmt12368/concurrent-job-processing-system/internal/job"
	"github.com/mmt12368/concurrent-job-processing-system/internal/metrics"
	"github.com/mmt12368/concurrent-job-processing-system/internal/worker"
)

// Manager is the public API for submitting and managing jobs.
// It provides a high-level interface to the worker pool and metrics.
type Manager struct {
	pool    *worker.Pool
	metrics *metrics.Metrics
	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.RWMutex
	started bool
}

// Config holds configuration for the job manager.
type Config struct {
	WorkerCount int  // Number of concurrent workers
	QueueSize   int  // Size of the job queue buffer
	EnableMetrics bool // Whether to collect Prometheus metrics
}

// DefaultConfig returns a default manager configuration.
func DefaultConfig() Config {
	return Config{
		WorkerCount:   5,
		QueueSize:     100,
		EnableMetrics: true,
	}
}

// New creates a new job manager with the given configuration.
func New(config Config) *Manager {
	ctx, cancel := context.WithCancel(context.Background())

	var m *metrics.Metrics
	if config.EnableMetrics {
		m = metrics.NewMetrics()
	}

	poolConfig := worker.Config{
		WorkerCount: config.WorkerCount,
		QueueSize:   config.QueueSize,
	}

	// Set up metrics callback if metrics are enabled
	if m != nil {
		poolConfig.MetricsCallback = func(result job.Result) {
			m.RecordJobResult(result)
			m.DecJobsInProgress()
		}
	}

	pool := worker.NewPool(poolConfig)

	mgr := &Manager{
		pool:    pool,
		metrics: m,
		ctx:     ctx,
		cancel:  cancel,
		started: false,
	}

	// Set initial metrics
	if m != nil {
		m.SetActiveWorkers(config.WorkerCount)
	}

	return mgr
}

// Start initializes the job manager and starts processing jobs.
// This must be called before submitting jobs.
func (m *Manager) Start() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.started {
		return fmt.Errorf("manager already started")
	}

	m.pool.Start()
	m.started = true

	// Start metrics updater if enabled
	if m.metrics != nil {
		go m.updateMetrics()
	}

	return nil
}

// Submit adds a job to the processing queue.
func (m *Manager) Submit(j job.Job) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if !m.started {
		return fmt.Errorf("manager not started")
	}

	if m.metrics != nil {
		m.metrics.IncJobsInProgress()
	}

	return m.pool.Submit(j)
}

// SubmitWithTimeout adds a job with a submission timeout.
func (m *Manager) SubmitWithTimeout(j job.Job, timeout time.Duration) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if !m.started {
		return fmt.Errorf("manager not started")
	}

	if m.metrics != nil {
		m.metrics.IncJobsInProgress()
	}

	return m.pool.SubmitWithTimeout(j, timeout)
}

// GetJobResult retrieves the result for a specific job ID.
func (m *Manager) GetJobResult(jobID string) (job.Result, error) {
	result, found := m.pool.GetResult(jobID)
	if !found {
		return job.Result{}, fmt.Errorf("job not found: %s", jobID)
	}
	return result, nil
}

// GetAllResults returns all job results.
func (m *Manager) GetAllResults() map[string]job.Result {
	return m.pool.GetAllResults()
}

// GetStats returns current statistics about job processing.
func (m *Manager) GetStats() worker.Stats {
	return m.pool.GetStats()
}

// Stop gracefully shuts down the job manager.
// It waits for all in-flight jobs to complete.
func (m *Manager) Stop() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.started {
		return fmt.Errorf("manager not started")
	}

	m.cancel()
	m.pool.Stop()
	m.started = false

	return nil
}

// StopWithTimeout gracefully shuts down with a timeout.
// If the timeout is reached, it forces shutdown.
func (m *Manager) StopWithTimeout(timeout time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.started {
		return fmt.Errorf("manager not started")
	}

	m.cancel()
	err := m.pool.StopWithTimeout(timeout)
	m.started = false

	return err
}

// IsRunning returns whether the manager is currently running.
func (m *Manager) IsRunning() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.started && m.pool.IsRunning()
}

// updateMetrics periodically updates gauge metrics.
func (m *Manager) updateMetrics() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-m.ctx.Done():
			return
		case <-ticker.C:
			stats := m.pool.GetStats()
			m.metrics.UpdateQueueSize(stats.QueueLength)
		}
	}
}

// GetMetrics returns the metrics instance (for testing or custom metrics).
func (m *Manager) GetMetrics() *metrics.Metrics {
	return m.metrics
}

