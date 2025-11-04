# Quick Start Guide

Get up and running with the Concurrent Job Processing System in 5 minutes!

## 1. Install Dependencies

```bash
cd /Users/mmt12368/Documents/GitHub/Concurrent-Job-Processing-System
make deps
```

This downloads all required Go modules.

## 2. Build the Project

```bash
make build
```

This creates two binaries in the `bin/` directory:
- `bin/server` - REST API server
- `bin/example` - Example application

## 3. Run the Example

```bash
make run-example
```

This demonstrates:
- Creating and submitting different job types
- Processing jobs with worker pool
- Retrieving results
- Collecting statistics

**Note:** Some examples (like image processing) require test files in the `testdata/` directory.

## 4. Run the API Server

In one terminal:

```bash
make run-api
```

The server starts on `http://localhost:8080`

## 5. Test the API

In another terminal, submit a report job:

```bash
curl -X POST http://localhost:8080/api/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "type": "report",
    "params": {
      "title": "Test Report",
      "headers": ["ID", "Name", "Value"],
      "data": [
        ["1", "Alice", "100"],
        ["2", "Bob", "200"]
      ],
      "output_path": "output/test_report.csv",
      "format": "csv"
    }
  }'
```

You'll receive a response with a job ID:

```json
{
  "job_id": "550e8400-e29b-41d4-a716-446655440000",
  "type": "report",
  "status": "pending",
  "message": "Job submitted successfully"
}
```

## 6. Check Job Status

```bash
curl http://localhost:8080/api/jobs/{job-id}
```

Replace `{job-id}` with the ID from step 5.

## 7. View Statistics

```bash
curl http://localhost:8080/api/stats
```

## 8. View Metrics

```bash
curl http://localhost:8080/metrics
```

This shows Prometheus-format metrics.

## 9. Run Tests

```bash
make test
```

Or with coverage:

```bash
make coverage
```

This creates `coverage.html` you can open in a browser.

## Common Commands

```bash
# Build everything
make build

# Run tests
make test

# Generate coverage report
make coverage

# Run benchmarks
make bench

# Format code
make fmt

# Run linter
make lint

# Clean build artifacts
make clean
```

## Example Outputs

After running jobs, check the `output/` directory:
- `output/reports/` - Generated CSV and PDF reports
- `output/images/` - Processed images

## Next Steps

1. **Read the full README** - More detailed documentation
2. **Check TESTING.md** - Comprehensive testing guide
3. **Explore the code** - Well-commented source code
4. **Customize** - Modify for your use case

## Troubleshooting

### Build Fails

```bash
# Clean and rebuild
make clean
make deps
make build
```

### Tests Fail

```bash
# Run tests with verbose output
go test -v ./...
```

### Server Won't Start

- Check if port 8080 is already in use
- Modify the port in `cmd/server/main.go` if needed

### Image Jobs Fail

- Add a test image to `testdata/test_image.jpg`
- Ensure the `output/images/` directory exists

## Architecture Overview

```
┌─────────────┐
│   Client    │
│  (REST API) │
└──────┬──────┘
       │
       ▼
┌─────────────┐      ┌──────────────┐
│   Manager   │─────▶│  Metrics     │
└──────┬──────┘      └──────────────┘
       │
       ▼
┌─────────────┐      ┌──────────────┐
│   Worker    │      │   Worker     │
│    Pool     │─────▶│   (1..N)     │
└──────┬──────┘      └──────┬───────┘
       │                    │
       ▼                    ▼
┌─────────────────────────────────┐
│         Job Queue               │
│  (Buffered Channel)             │
└─────────────────────────────────┘
       │
       ▼
┌─────────────────────────────────┐
│  Jobs: Email, Image, Report     │
└─────────────────────────────────┘
```

## Key Concepts

1. **Job Interface** - All jobs implement `Execute(ctx context.Context) error`
2. **Worker Pool** - Fixed number of goroutines processing jobs
3. **Channels** - Jobs distributed via buffered channels
4. **Context** - Graceful cancellation and timeout support
5. **Metrics** - Prometheus-compatible metrics for monitoring

## Getting Help

- Check the [README.md](README.md) for detailed documentation
- Review [TESTING.md](TESTING.md) for testing guidance
- Look at example code in `cmd/example/main.go`
- Review API handlers in `api/handlers.go`

Enjoy using the Concurrent Job Processing System! 🚀

