package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mmt12368/concurrent-job-processing-system/pkg/jobmanager"
)

func setupTestServer(t *testing.T) (*Server, *jobmanager.Manager) {
	config := jobmanager.DefaultConfig()
	config.WorkerCount = 2
	config.QueueSize = 10
	config.EnableMetrics = false

	manager := jobmanager.New(config)
	if err := manager.Start(); err != nil {
		t.Fatalf("Failed to start manager: %v", err)
	}

	serverConfig := DefaultServerConfig()
	server := NewServer(manager, serverConfig)

	return server, manager
}

func TestHealthEndpoint(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()

	server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response HealthResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.Status != "ok" {
		t.Errorf("Expected status 'ok', got '%s'", response.Status)
	}

	if !response.Running {
		t.Error("Expected manager to be running")
	}
}

func TestStatsEndpoint(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	req := httptest.NewRequest("GET", "/api/stats", nil)
	w := httptest.NewRecorder()

	server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var stats map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&stats); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if _, ok := stats["worker_count"]; !ok {
		t.Error("Expected worker_count in stats")
	}
}

func TestSubmitReportJob(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	// Create a report job submission
	submission := JobSubmission{
		Type: "report",
		Params: map[string]interface{}{
			"title":       "Test Report",
			"headers":     []interface{}{"Name", "Value"},
			"data":        []interface{}{[]interface{}{"Item1", "100"}, []interface{}{"Item2", "200"}},
			"output_path": "/tmp/test_report.csv",
			"format":      "csv",
		},
	}

	body, _ := json.Marshal(submission)
	req := httptest.NewRequest("POST", "/api/jobs", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", w.Code)
		t.Logf("Response: %s", w.Body.String())
	}

	var response JobResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response.JobID == "" {
		t.Error("Expected job ID in response")
	}

	if response.Type != "report" {
		t.Errorf("Expected type 'report', got '%s'", response.Type)
	}

	// Give the job time to process
	time.Sleep(200 * time.Millisecond)

	// Check job status
	req = httptest.NewRequest("GET", "/api/jobs/"+response.JobID, nil)
	w = httptest.NewRecorder()
	server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestSubmitInvalidJob(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	tests := []struct {
		name       string
		submission JobSubmission
		expectCode int
	}{
		{
			name: "unknown job type",
			submission: JobSubmission{
				Type:   "unknown",
				Params: map[string]interface{}{},
			},
			expectCode: http.StatusBadRequest,
		},
		{
			name: "invalid email job",
			submission: JobSubmission{
				Type: "email",
				Params: map[string]interface{}{
					// Missing required fields
				},
			},
			expectCode: http.StatusBadRequest,
		},
		{
			name: "invalid report job",
			submission: JobSubmission{
				Type: "report",
				Params: map[string]interface{}{
					"title": "Test",
					// Missing required fields
				},
			},
			expectCode: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.submission)
			req := httptest.NewRequest("POST", "/api/jobs", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			server.Router().ServeHTTP(w, req)

			if w.Code != tt.expectCode {
				t.Errorf("Expected status %d, got %d", tt.expectCode, w.Code)
			}
		})
	}
}

func TestGetNonExistentJob(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	req := httptest.NewRequest("GET", "/api/jobs/non-existent-id", nil)
	w := httptest.NewRecorder()

	server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestListJobs(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	// Submit a couple of jobs first
	submissions := []JobSubmission{
		{
			Type: "report",
			Params: map[string]interface{}{
				"title":       "Report 1",
				"headers":     []interface{}{"Col1"},
				"data":        []interface{}{[]interface{}{"Data1"}},
				"output_path": "/tmp/report1.csv",
				"format":      "csv",
			},
		},
		{
			Type: "report",
			Params: map[string]interface{}{
				"title":       "Report 2",
				"headers":     []interface{}{"Col1"},
				"data":        []interface{}{[]interface{}{"Data2"}},
				"output_path": "/tmp/report2.csv",
				"format":      "csv",
			},
		},
	}

	for _, sub := range submissions {
		body, _ := json.Marshal(sub)
		req := httptest.NewRequest("POST", "/api/jobs", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		server.Router().ServeHTTP(w, req)
	}

	// List all jobs
	req := httptest.NewRequest("GET", "/api/jobs", nil)
	w := httptest.NewRecorder()
	server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var results map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&results); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(results) < 2 {
		t.Errorf("Expected at least 2 jobs, got %d", len(results))
	}
}

func TestCORSHeaders(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	req := httptest.NewRequest("OPTIONS", "/api/health", nil)
	w := httptest.NewRecorder()

	server.Router().ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Expected CORS headers to be set")
	}

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200 for OPTIONS, got %d", w.Code)
	}
}

func TestInvalidJSON(t *testing.T) {
	server, manager := setupTestServer(t)
	defer manager.Stop()

	req := httptest.NewRequest("POST", "/api/jobs", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	server.Router().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400 for invalid JSON, got %d", w.Code)
	}
}

