package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	
	"github.com/mmt12368/concurrent-job-processing-system/internal/job"
)

// Metrics holds all Prometheus metrics for the job processing system.
type Metrics struct {
	// Counter for total jobs processed
	JobsTotal *prometheus.CounterVec

	// Counter for failed jobs
	JobsFailed *prometheus.CounterVec

	// Counter for completed jobs
	JobsCompleted *prometheus.CounterVec

	// Histogram for job duration
	JobDuration *prometheus.HistogramVec

	// Gauge for current queue size
	QueueSize prometheus.Gauge

	// Gauge for active workers
	ActiveWorkers prometheus.Gauge

	// Gauge for jobs in progress
	JobsInProgress prometheus.Gauge
}

// NewMetrics creates and registers all Prometheus metrics.
func NewMetrics() *Metrics {
	return &Metrics{
		JobsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "jobs_total",
				Help: "Total number of jobs processed by type and status",
			},
			[]string{"type", "status"},
		),
		JobsFailed: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "jobs_failed_total",
				Help: "Total number of failed jobs by type",
			},
			[]string{"type"},
		),
		JobsCompleted: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "jobs_completed_total",
				Help: "Total number of completed jobs by type",
			},
			[]string{"type"},
		),
		JobDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "job_duration_seconds",
				Help:    "Duration of job execution in seconds",
				Buckets: prometheus.ExponentialBuckets(0.1, 2, 10), // 0.1s to ~100s
			},
			[]string{"type", "status"},
		),
		QueueSize: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "job_queue_size",
				Help: "Current number of jobs in the queue",
			},
		),
		ActiveWorkers: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "active_workers",
				Help: "Number of active workers",
			},
		),
		JobsInProgress: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "jobs_in_progress",
				Help: "Number of jobs currently being processed",
			},
		),
	}
}

// RecordJobResult records metrics for a completed job.
func (m *Metrics) RecordJobResult(result job.Result) {
	jobType := result.JobType
	status := string(result.Status)

	// Increment total jobs counter
	m.JobsTotal.WithLabelValues(jobType, status).Inc()

	// Increment specific status counters
	switch result.Status {
	case job.StatusCompleted:
		m.JobsCompleted.WithLabelValues(jobType).Inc()
	case job.StatusFailed:
		m.JobsFailed.WithLabelValues(jobType).Inc()
	}

	// Record duration
	if result.Duration > 0 {
		m.JobDuration.WithLabelValues(jobType, status).Observe(result.Duration)
	}
}

// UpdateQueueSize updates the current queue size gauge.
func (m *Metrics) UpdateQueueSize(size int) {
	m.QueueSize.Set(float64(size))
}

// SetActiveWorkers sets the number of active workers.
func (m *Metrics) SetActiveWorkers(count int) {
	m.ActiveWorkers.Set(float64(count))
}

// IncJobsInProgress increments the jobs in progress counter.
func (m *Metrics) IncJobsInProgress() {
	m.JobsInProgress.Inc()
}

// DecJobsInProgress decrements the jobs in progress counter.
func (m *Metrics) DecJobsInProgress() {
	m.JobsInProgress.Dec()
}

// RecordJobSubmitted records when a job is submitted.
func (m *Metrics) RecordJobSubmitted(jobType string) {
	m.JobsTotal.WithLabelValues(jobType, string(job.StatusPending)).Inc()
}

// GetRegistry returns the default Prometheus registry.
// This is useful for testing and custom collectors.
func GetRegistry() *prometheus.Registry {
	return prometheus.DefaultRegisterer.(*prometheus.Registry)
}

