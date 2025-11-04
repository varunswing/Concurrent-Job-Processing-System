package job

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// MockJob is a simple job implementation for testing.
type MockJob struct {
	BaseJob
	ExecuteFunc func(ctx context.Context) error
	ShouldFail  bool
	Duration    time.Duration
}

func NewMockJob(id, jobType string, shouldFail bool, duration time.Duration) *MockJob {
	return &MockJob{
		BaseJob: BaseJob{
			JobID:     id,
			JobType:   jobType,
			CreatedTS: time.Now(),
		},
		ShouldFail: shouldFail,
		Duration:   duration,
	}
}

func (m *MockJob) Execute(ctx context.Context) error {
	if m.ExecuteFunc != nil {
		return m.ExecuteFunc(ctx)
	}

	// Simulate work
	select {
	case <-time.After(m.Duration):
		if m.ShouldFail {
			return context.DeadlineExceeded
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func TestBaseJob(t *testing.T) {
	job := BaseJob{
		JobID:     "test-123",
		JobType:   "test",
		CreatedTS: time.Now(),
	}

	if job.ID() != "test-123" {
		t.Errorf("Expected ID 'test-123', got '%s'", job.ID())
	}

	if job.Type() != "test" {
		t.Errorf("Expected Type 'test', got '%s'", job.Type())
	}

	if job.CreatedAt().IsZero() {
		t.Error("Expected non-zero CreatedAt")
	}
}

func TestMockJob(t *testing.T) {
	tests := []struct {
		name       string
		shouldFail bool
		duration   time.Duration
		timeout    time.Duration
		expectErr  bool
	}{
		{
			name:       "successful job",
			shouldFail: false,
			duration:   10 * time.Millisecond,
			timeout:    100 * time.Millisecond,
			expectErr:  false,
		},
		{
			name:       "failed job",
			shouldFail: true,
			duration:   10 * time.Millisecond,
			timeout:    100 * time.Millisecond,
			expectErr:  true,
		},
		{
			name:       "context cancelled",
			shouldFail: false,
			duration:   100 * time.Millisecond,
			timeout:    10 * time.Millisecond,
			expectErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := NewMockJob("test-job", "mock", tt.shouldFail, tt.duration)
			
			ctx, cancel := context.WithTimeout(context.Background(), tt.timeout)
			defer cancel()

			err := job.Execute(ctx)
			
			if tt.expectErr && err == nil {
				t.Error("Expected error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no error, got %v", err)
			}
		})
	}
}

func TestEmailJobValidation(t *testing.T) {
	tests := []struct {
		name      string
		job       *EmailJob
		expectErr bool
	}{
		{
			name: "valid email job",
			job: &EmailJob{
				BaseJob:  BaseJob{JobID: "1", JobType: "email"},
				From:     "sender@example.com",
				To:       []string{"recipient@example.com"},
				Subject:  "Test",
				Body:     "Test body",
				SMTPHost: "localhost",
				SMTPPort: "1025",
			},
			expectErr: false,
		},
		{
			name: "missing from",
			job: &EmailJob{
				BaseJob:  BaseJob{JobID: "2", JobType: "email"},
				To:       []string{"recipient@example.com"},
				Subject:  "Test",
				SMTPHost: "localhost",
				SMTPPort: "1025",
			},
			expectErr: true,
		},
		{
			name: "missing to",
			job: &EmailJob{
				BaseJob:  BaseJob{JobID: "3", JobType: "email"},
				From:     "sender@example.com",
				Subject:  "Test",
				SMTPHost: "localhost",
				SMTPPort: "1025",
			},
			expectErr: true,
		},
		{
			name: "missing SMTP host",
			job: &EmailJob{
				BaseJob: BaseJob{JobID: "4", JobType: "email"},
				From:    "sender@example.com",
				To:      []string{"recipient@example.com"},
				Subject: "Test",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.job.Validate()
			if tt.expectErr && err == nil {
				t.Error("Expected validation error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no validation error, got %v", err)
			}
		})
	}
}

func TestReportJobValidation(t *testing.T) {
	tests := []struct {
		name      string
		job       *ReportJob
		expectErr bool
	}{
		{
			name: "valid CSV report",
			job: &ReportJob{
				BaseJob:    BaseJob{JobID: "1", JobType: "report"},
				Title:      "Test Report",
				Headers:    []string{"Col1", "Col2"},
				Data:       [][]string{{"A", "B"}, {"C", "D"}},
				OutputPath: "/tmp/test.csv",
				Format:     FormatCSV,
			},
			expectErr: false,
		},
		{
			name: "valid PDF report",
			job: &ReportJob{
				BaseJob:    BaseJob{JobID: "2", JobType: "report"},
				Title:      "Test Report",
				Headers:    []string{"Col1", "Col2"},
				Data:       [][]string{{"A", "B"}},
				OutputPath: "/tmp/test.pdf",
				Format:     FormatPDF,
			},
			expectErr: false,
		},
		{
			name: "missing title",
			job: &ReportJob{
				BaseJob:    BaseJob{JobID: "3", JobType: "report"},
				Headers:    []string{"Col1"},
				OutputPath: "/tmp/test.csv",
				Format:     FormatCSV,
			},
			expectErr: true,
		},
		{
			name: "invalid format",
			job: &ReportJob{
				BaseJob:    BaseJob{JobID: "4", JobType: "report"},
				Title:      "Test",
				Headers:    []string{"Col1"},
				OutputPath: "/tmp/test.txt",
				Format:     "invalid",
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.job.Validate()
			if tt.expectErr && err == nil {
				t.Error("Expected validation error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no validation error, got %v", err)
			}
		})
	}
}

func TestReportJobExecute(t *testing.T) {
	tmpDir := t.TempDir()

	tests := []struct {
		name       string
		job        *ReportJob
		expectErr  bool
		checkFile  bool
	}{
		{
			name: "generate CSV",
			job: NewReportJob(
				"Test CSV Report",
				[]string{"Name", "Age"},
				[][]string{{"Alice", "30"}, {"Bob", "25"}},
				filepath.Join(tmpDir, "test.csv"),
				FormatCSV,
			),
			expectErr: false,
			checkFile: true,
		},
		{
			name: "generate PDF",
			job: NewReportJob(
				"Test PDF Report",
				[]string{"Name", "Age"},
				[][]string{{"Alice", "30"}, {"Bob", "25"}},
				filepath.Join(tmpDir, "test.pdf"),
				FormatPDF,
			),
			expectErr: false,
			checkFile: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			err := tt.job.Execute(ctx)

			if tt.expectErr && err == nil {
				t.Error("Expected error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no error, got %v", err)
			}

			if tt.checkFile {
				if _, err := os.Stat(tt.job.OutputPath); os.IsNotExist(err) {
					t.Errorf("Expected output file %s to exist", tt.job.OutputPath)
				}
			}
		})
	}
}

func TestImageJobValidation(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.jpg")
	os.WriteFile(testFile, []byte("test"), 0644)

	tests := []struct {
		name      string
		job       *ImageJob
		expectErr bool
	}{
		{
			name: "valid image job",
			job: &ImageJob{
				BaseJob:    BaseJob{JobID: "1", JobType: "image"},
				InputPath:  testFile,
				OutputPath: filepath.Join(tmpDir, "output.jpg"),
				Operation:  OpResize,
				Width:      800,
				Height:     600,
				Quality:    85,
			},
			expectErr: false,
		},
		{
			name: "missing input path",
			job: &ImageJob{
				BaseJob:    BaseJob{JobID: "2", JobType: "image"},
				OutputPath: filepath.Join(tmpDir, "output.jpg"),
				Operation:  OpResize,
			},
			expectErr: true,
		},
		{
			name: "non-existent input file",
			job: &ImageJob{
				BaseJob:    BaseJob{JobID: "3", JobType: "image"},
				InputPath:  "/non/existent/file.jpg",
				OutputPath: filepath.Join(tmpDir, "output.jpg"),
				Operation:  OpResize,
			},
			expectErr: true,
		},
		{
			name: "invalid quality",
			job: &ImageJob{
				BaseJob:    BaseJob{JobID: "4", JobType: "image"},
				InputPath:  testFile,
				OutputPath: filepath.Join(tmpDir, "output.jpg"),
				Operation:  OpResize,
				Quality:    150, // Invalid: > 100
			},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.job.Validate()
			if tt.expectErr && err == nil {
				t.Error("Expected validation error, got nil")
			}
			if !tt.expectErr && err != nil {
				t.Errorf("Expected no validation error, got %v", err)
			}
		})
	}
}

