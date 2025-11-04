# Concurrent Job Processing System

A production-ready Go system for concurrent job processing using worker pools, channels, and interfaces. This system efficiently handles various types of tasks (email sending, image processing, report generation) with Prometheus metrics, graceful shutdown, and both programmatic and REST API interfaces.

## 🚀 Features

- **Job Interface & Polymorphism** - Flexible job interface with multiple concrete implementations
- **Worker Pool Pattern** - Configurable pool of workers processing jobs concurrently
- **Multiple Job Types**:
  - 📧 **EmailJob** - Send emails via SMTP with customizable templates
  - 🖼️ **ImageJob** - Process images (resize, crop, watermark, filters)
  - 📊 **ReportJob** - Generate CSV and PDF reports from data
- **Prometheus Metrics** - Comprehensive metrics for monitoring and observability
- **REST API** - HTTP API for job submission and status tracking
- **Graceful Shutdown** - Context-based cancellation with proper cleanup
- **Comprehensive Testing** - Unit tests, integration tests, and benchmarks

## 📋 Table of Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [Architecture](#architecture)
- [Usage](#usage)
  - [Programmatic API](#programmatic-api)
  - [REST API](#rest-api)
- [Job Types](#job-types)
- [Configuration](#configuration)
- [Testing](#testing)
- [Monitoring](#monitoring)
- [Examples](#examples)

## 🛠️ Installation

### Prerequisites

- Go 1.21 or higher
- Make (optional, for using Makefile commands)

### Clone and Build

```bash
git clone https://github.com/mmt12368/concurrent-job-processing-system.git
cd concurrent-job-processing-system

# Download dependencies
make deps

# Build binaries
make build
```

## ⚡ Quick Start

### Run the Example

```bash
make run-example
```

This will demonstrate all three job types (Email, Image, Report) with a simple programmatic interface.

### Run the API Server

```bash
make run-api
```

The server will start on `http://localhost:8080` with the following endpoints:

- `POST /api/jobs` - Submit a new job
- `GET /api/jobs/{id}` - Get job status
- `GET /api/jobs` - List all jobs
- `GET /api/health` - Health check
- `GET /api/stats` - Get statistics
- `GET /metrics` - Prometheus metrics

## 🏗️ Architecture

### Project Structure

```
concurrent-job-processing-system/
├── cmd/
│   ├── server/         # REST API server
│   └── example/        # Example usage
├── internal/
│   ├── job/           # Job interface and implementations
│   ├── worker/        # Worker pool implementation
│   └── metrics/       # Prometheus metrics
├── api/               # HTTP handlers and middleware
├── pkg/
│   └── jobmanager/    # Public API
└── testdata/          # Test files
```

### Core Components

1. **Job Interface** - Defines the contract for all job types
2. **Worker** - Processes jobs from a channel
3. **Pool** - Manages multiple workers and job distribution
4. **Manager** - High-level API for job submission and lifecycle
5. **API Server** - REST interface for remote job submission

## 📖 Usage

### Programmatic API

```go
package main

import (
    "github.com/mmt12368/concurrent-job-processing-system/internal/job"
    "github.com/mmt12368/concurrent-job-processing-system/pkg/jobmanager"
)

func main() {
    // Create and configure manager
    config := jobmanager.DefaultConfig()
    config.WorkerCount = 5
    config.QueueSize = 100
    
    manager := jobmanager.New(config)
    manager.Start()
    defer manager.Stop()
    
    // Submit a report job
    reportJob := job.NewReportJob(
        "Sales Report",
        []string{"Product", "Sales"},
        [][]string{{"Widget", "100"}, {"Gadget", "200"}},
        "output/report.csv",
        job.FormatCSV,
    )
    
    if err := manager.Submit(reportJob); err != nil {
        log.Fatal(err)
    }
    
    // Check job status
    result, _ := manager.GetJobResult(reportJob.ID())
    fmt.Printf("Job %s: %s\n", result.JobID, result.Status)
}
```

### REST API

#### Submit an Email Job

```bash
curl -X POST http://localhost:8080/api/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "type": "email",
    "params": {
      "from": "sender@example.com",
      "to": ["recipient@example.com"],
      "subject": "Test Email",
      "body": "Hello from job processor!",
      "smtp_host": "localhost",
      "smtp_port": "1025"
    }
  }'
```

#### Submit an Image Processing Job

```bash
curl -X POST http://localhost:8080/api/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "type": "image",
    "params": {
      "input_path": "testdata/image.jpg",
      "output_path": "output/resized.jpg",
      "operation": "resize",
      "width": 800,
      "height": 600
    }
  }'
```

#### Submit a Report Generation Job

```bash
curl -X POST http://localhost:8080/api/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "type": "report",
    "params": {
      "title": "User Report",
      "headers": ["ID", "Name", "Status"],
      "data": [
        ["1", "Alice", "Active"],
        ["2", "Bob", "Inactive"]
      ],
      "output_path": "output/users.pdf",
      "format": "pdf"
    }
  }'
```

#### Check Job Status

```bash
curl http://localhost:8080/api/jobs/{job-id}
```

## 🔧 Job Types

### EmailJob

Sends emails via SMTP with support for multiple recipients and custom templates.

**Parameters:**
- `from` - Sender email address
- `to` - Array of recipient email addresses
- `subject` - Email subject
- `body` - Email body (plain text)
- `smtp_host` - SMTP server hostname
- `smtp_port` - SMTP server port
- `smtp_user` - (optional) SMTP username
- `smtp_pass` - (optional) SMTP password

### ImageJob

Processes images with various operations using the imaging library.

**Operations:**
- `resize` - Resize image to specified dimensions
- `crop` - Crop image from center
- `watermark` - Add text watermark
- `grayscale` - Convert to grayscale
- `blur` - Apply blur effect

**Parameters:**
- `input_path` - Path to input image
- `output_path` - Path for output image
- `operation` - Operation type
- `width`, `height` - (optional) Dimensions for resize/crop
- `quality` - (optional) JPEG quality (1-100, default: 85)
- `watermark` - (optional) Watermark text

### ReportJob

Generates reports from data in CSV or PDF format.

**Formats:**
- `csv` - Comma-separated values
- `pdf` - PDF document with formatted table

**Parameters:**
- `title` - Report title
- `headers` - Array of column headers
- `data` - 2D array of data rows
- `output_path` - Path for output file
- `format` - Output format (csv or pdf)

## ⚙️ Configuration

### Job Manager Configuration

```go
config := jobmanager.Config{
    WorkerCount:   10,    // Number of concurrent workers
    QueueSize:     200,   // Job queue buffer size
    EnableMetrics: true,  // Enable Prometheus metrics
}
```

### API Server Configuration

```go
serverConfig := api.ServerConfig{
    Address: ":8080",           // Server address
    Timeout: 30 * time.Second,  // Request timeout
}
```

## 🧪 Testing

### Run All Tests

```bash
make test
```

### Run Tests with Coverage

```bash
make coverage
```

This generates a coverage report in `coverage.html`.

### Run Benchmarks

```bash
make bench
```

### Test Structure

- **Unit Tests** - Test individual components in isolation
- **Integration Tests** - Test complete workflows
- **Mock Jobs** - Simulate job execution for testing
- **API Tests** - Test HTTP endpoints with httptest
- **Benchmarks** - Measure throughput and performance

## 📊 Monitoring

### Prometheus Metrics

The system exposes Prometheus metrics at `/metrics`:

**Counters:**
- `jobs_total` - Total jobs processed (by type and status)
- `jobs_completed_total` - Successfully completed jobs (by type)
- `jobs_failed_total` - Failed jobs (by type)

**Histograms:**
- `job_duration_seconds` - Job execution duration (by type and status)

**Gauges:**
- `job_queue_size` - Current queue size
- `active_workers` - Number of active workers
- `jobs_in_progress` - Jobs currently being processed

### Statistics API

Get real-time statistics via REST API:

```bash
curl http://localhost:8080/api/stats
```

Response:
```json
{
  "worker_count": 10,
  "queue_size": 200,
  "queue_length": 5,
  "total_jobs": 150,
  "completed_jobs": 140,
  "failed_jobs": 5,
  "pending_jobs": 5
}
```

## 📚 Examples

See `cmd/example/main.go` for a comprehensive example demonstrating:
- Manager configuration and lifecycle
- Submitting different job types
- Retrieving job results
- Collecting statistics
- Graceful shutdown

## 🛡️ Error Handling

- **Context Cancellation** - Jobs respect context cancellation
- **Validation** - Input validation before job execution
- **Graceful Degradation** - Queue full errors instead of blocking
- **Timeout Support** - Submit jobs with timeout

## 🚦 Graceful Shutdown

The system handles SIGINT and SIGTERM signals gracefully:

1. Stop accepting new jobs
2. Wait for in-flight jobs to complete (with timeout)
3. Close workers and channels
4. Flush metrics

```go
// Shutdown with 30 second timeout
manager.StopWithTimeout(30 * time.Second)
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## 📝 License

This project is licensed under the MIT License.

## 🙏 Acknowledgments

Built with:
- [gorilla/mux](https://github.com/gorilla/mux) - HTTP routing
- [prometheus/client_golang](https://github.com/prometheus/client_golang) - Metrics
- [disintegration/imaging](https://github.com/disintegration/imaging) - Image processing
- [jung-kurt/gofpdf](https://github.com/jung-kurt/gofpdf) - PDF generation

## 📞 Support

For issues, questions, or contributions, please open an issue on GitHub.
