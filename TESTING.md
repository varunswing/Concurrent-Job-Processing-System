# Testing Guide

This document provides detailed information about testing the Concurrent Job Processing System.

## Table of Contents

- [Running Tests](#running-tests)
- [Test Structure](#test-structure)
- [Writing Tests](#writing-tests)
- [Benchmarks](#benchmarks)
- [Integration Testing](#integration-testing)

## Running Tests

### Run All Tests

```bash
make test
```

This runs all unit tests with race detection enabled.

### Run Tests with Coverage

```bash
make coverage
```

This generates:
- `coverage.out` - Coverage data file
- `coverage.html` - HTML coverage report (open in browser)

### Run Specific Package Tests

```bash
# Test job package
go test -v ./internal/job

# Test worker package
go test -v ./internal/worker

# Test API package
go test -v ./api
```

### Run Specific Test

```bash
go test -v -run TestWorkerProcessJob ./internal/worker
```

## Test Structure

### Unit Tests

Located alongside the code they test with `_test.go` suffix:

- `internal/job/job_test.go` - Job interface and implementations
- `internal/worker/worker_test.go` - Worker and pool functionality
- `api/handlers_test.go` - HTTP API endpoints
- `pkg/jobmanager/manager_test.go` - Job manager tests

### Mock Implementations

Tests use mock implementations to isolate components:

```go
type mockJob struct {
    id         string
    jobType    string
    duration   time.Duration
    shouldFail bool
}

func (m *mockJob) Execute(ctx context.Context) error {
    // Simulate work
}
```

### Table-Driven Tests

Most tests use table-driven patterns:

```go
tests := []struct {
    name      string
    input     interface{}
    expected  interface{}
    expectErr bool
}{
    {"case 1", input1, expected1, false},
    {"case 2", input2, expected2, true},
}

for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) {
        // Test logic
    })
}
```

## Writing Tests

### Job Tests

When testing new job types:

1. Test validation logic
2. Test successful execution
3. Test failure cases
4. Test context cancellation

Example:

```go
func TestMyJobValidation(t *testing.T) {
    job := &MyJob{/* invalid params */}
    if err := job.Validate(); err == nil {
        t.Error("Expected validation error")
    }
}

func TestMyJobExecute(t *testing.T) {
    job := &MyJob{/* valid params */}
    ctx := context.Background()
    
    if err := job.Execute(ctx); err != nil {
        t.Errorf("Execution failed: %v", err)
    }
}
```

### Worker Pool Tests

Test concurrent behavior:

```go
func TestPoolConcurrency(t *testing.T) {
    pool := NewPool(Config{
        WorkerCount: 5,
        QueueSize:   50,
    })
    pool.Start()
    defer pool.Stop()
    
    // Submit jobs concurrently
    for i := 0; i < 20; i++ {
        pool.Submit(mockJob{id: fmt.Sprintf("%d", i)})
    }
    
    // Verify results
}
```

### API Tests

Use `httptest` for HTTP endpoint testing:

```go
func TestSubmitJob(t *testing.T) {
    server := setupTestServer(t)
    
    body := /* JSON request */
    req := httptest.NewRequest("POST", "/api/jobs", body)
    w := httptest.NewRecorder()
    
    server.Router().ServeHTTP(w, req)
    
    if w.Code != http.StatusCreated {
        t.Errorf("Expected 201, got %d", w.Code)
    }
}
```

## Benchmarks

### Running Benchmarks

```bash
make bench
```

Or with memory allocation stats:

```bash
go test -bench=. -benchmem ./...
```

### Available Benchmarks

- `BenchmarkPoolThroughput` - Measures job processing throughput
- `BenchmarkManagerThroughput` - Measures manager performance

### Writing Benchmarks

```go
func BenchmarkMyFunction(b *testing.B) {
    setup()
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        myFunction()
    }
}
```

## Integration Testing

### Full Workflow Tests

Integration tests verify complete workflows:

1. Start manager
2. Submit jobs
3. Wait for completion
4. Verify results
5. Check metrics
6. Cleanup

### Example Integration Test

```go
func TestFullWorkflow(t *testing.T) {
    // Setup
    manager := jobmanager.New(jobmanager.DefaultConfig())
    manager.Start()
    defer manager.Stop()
    
    // Submit various job types
    jobs := []job.Job{
        job.NewReportJob(/* params */),
        job.NewEmailJob(/* params */),
    }
    
    for _, j := range jobs {
        if err := manager.Submit(j); err != nil {
            t.Fatalf("Submit failed: %v", err)
        }
    }
    
    // Wait for completion
    time.Sleep(1 * time.Second)
    
    // Verify all jobs completed
    stats := manager.GetStats()
    if stats.CompletedJobs != len(jobs) {
        t.Errorf("Expected %d completed, got %d", 
            len(jobs), stats.CompletedJobs)
    }
}
```

## Test Coverage Goals

- **Minimum**: 70% overall coverage
- **Target**: 80%+ coverage
- **Critical paths**: 90%+ coverage

### Checking Coverage

```bash
make coverage
# Open coverage.html in browser
```

### Coverage by Package

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

## Continuous Integration

For CI/CD pipelines:

```bash
# Run tests with race detection
go test -race -coverprofile=coverage.out ./...

# Check coverage threshold
go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//'
```

## Debugging Tests

### Verbose Output

```bash
go test -v ./...
```

### Run with Race Detector

```bash
go test -race ./...
```

### Run Specific Test with Debug Output

```bash
go test -v -run TestName ./package -test.v
```

## Best Practices

1. **Isolation** - Each test should be independent
2. **Cleanup** - Use `defer` for cleanup operations
3. **Mocking** - Mock external dependencies
4. **Timeouts** - Use context with timeout for async operations
5. **Table-Driven** - Use table-driven tests for multiple scenarios
6. **Parallel** - Mark independent tests with `t.Parallel()`
7. **Race Detection** - Always run with `-race` flag
8. **Coverage** - Aim for high coverage, but focus on critical paths

## Troubleshooting

### Tests Hanging

- Check for missing context cancellation
- Verify channels are properly closed
- Add timeouts to tests

### Flaky Tests

- Avoid time.Sleep, use channels for synchronization
- Increase timeouts for CI environments
- Check for race conditions

### Memory Leaks

- Run with race detector
- Use `testing.T.Cleanup()` for resources
- Verify goroutines terminate

## Additional Resources

- [Go Testing Package](https://pkg.go.dev/testing)
- [Table Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [Advanced Testing in Go](https://www.youtube.com/watch?v=8hQG7QlcLBk)

