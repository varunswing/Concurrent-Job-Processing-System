package job

import (
	"context"
	"time"
)

// Job is the interface that all job types must implement.
// Each job must be able to execute itself within a given context.
type Job interface {
	// Execute performs the job's work.
	// It should respect context cancellation and return an error if the job fails.
	Execute(ctx context.Context) error

	// ID returns the unique identifier for this job.
	ID() string

	// Type returns the type name of the job (e.g., "email", "image", "report").
	Type() string

	// CreatedAt returns the time when the job was created.
	CreatedAt() time.Time
}

// BaseJob contains common fields for all job types.
// Concrete job types can embed this struct to inherit common functionality.
type BaseJob struct {
	JobID      string    `json:"id"`
	JobType    string    `json:"type"`
	CreatedTS  time.Time `json:"created_at"`
}

// ID returns the job's unique identifier.
func (b *BaseJob) ID() string {
	return b.JobID
}

// Type returns the job's type.
func (b *BaseJob) Type() string {
	return b.JobType
}

// CreatedAt returns the job's creation timestamp.
func (b *BaseJob) CreatedAt() time.Time {
	return b.CreatedTS
}

// Status represents the execution status of a job.
type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

// Result represents the outcome of a job execution.
type Result struct {
	JobID      string    `json:"job_id"`
	JobType    string    `json:"job_type"`
	Status     Status    `json:"status"`
	Error      string    `json:"error,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	Duration   float64   `json:"duration_seconds"`
}

