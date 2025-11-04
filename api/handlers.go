package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/mmt12368/concurrent-job-processing-system/internal/job"
	"github.com/mmt12368/concurrent-job-processing-system/pkg/jobmanager"
)

// Server represents the HTTP API server.
type Server struct {
	manager *jobmanager.Manager
	router  *mux.Router
	config  ServerConfig
}

// ServerConfig holds configuration for the API server.
type ServerConfig struct {
	Address string        // Server address (e.g., ":8080")
	Timeout time.Duration // Request timeout
}

// DefaultServerConfig returns default server configuration.
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Address: ":8080",
		Timeout: 30 * time.Second,
	}
}

// NewServer creates a new API server.
func NewServer(manager *jobmanager.Manager, config ServerConfig) *Server {
	s := &Server{
		manager: manager,
		router:  mux.NewRouter(),
		config:  config,
	}

	s.setupRoutes()
	return s
}

// setupRoutes configures all API routes.
func (s *Server) setupRoutes() {
	// Apply middleware
	s.router.Use(loggingMiddleware)
	s.router.Use(corsMiddleware)

	// API routes
	api := s.router.PathPrefix("/api").Subrouter()
	api.HandleFunc("/jobs", s.handleSubmitJob).Methods("POST", "OPTIONS")
	api.HandleFunc("/jobs/{id}", s.handleGetJob).Methods("GET", "OPTIONS")
	api.HandleFunc("/jobs", s.handleListJobs).Methods("GET", "OPTIONS")
	api.HandleFunc("/health", s.handleHealth).Methods("GET", "OPTIONS")
	api.HandleFunc("/stats", s.handleStats).Methods("GET", "OPTIONS")

	// Metrics endpoint
	s.router.Handle("/metrics", promhttp.Handler())
}

// JobSubmission represents a job submission request.
type JobSubmission struct {
	Type   string                 `json:"type"`
	Params map[string]interface{} `json:"params"`
}

// JobResponse represents a job response.
type JobResponse struct {
	JobID     string    `json:"job_id"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	Message   string    `json:"message,omitempty"`
}

// handleSubmitJob handles POST /api/jobs
func (s *Server) handleSubmitJob(w http.ResponseWriter, r *http.Request) {
	var submission JobSubmission
	if err := json.NewDecoder(r.Body).Decode(&submission); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Create job based on type
	j, err := s.createJob(submission)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Submit job to manager
	if err := s.manager.Submit(j); err != nil {
		respondError(w, http.StatusServiceUnavailable, fmt.Sprintf("Failed to submit job: %v", err))
		return
	}

	// Return job response
	response := JobResponse{
		JobID:     j.ID(),
		Type:      j.Type(),
		Status:    string(job.StatusPending),
		CreatedAt: j.CreatedAt(),
		Message:   "Job submitted successfully",
	}

	respondJSON(w, http.StatusCreated, response)
}

// handleGetJob handles GET /api/jobs/{id}
func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	jobID := vars["id"]

	result, err := s.manager.GetJobResult(jobID)
	if err != nil {
		respondError(w, http.StatusNotFound, "Job not found")
		return
	}

	respondJSON(w, http.StatusOK, result)
}

// handleListJobs handles GET /api/jobs
func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	results := s.manager.GetAllResults()
	respondJSON(w, http.StatusOK, results)
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	Status  string    `json:"status"`
	Uptime  string    `json:"uptime"`
	Time    time.Time `json:"time"`
	Running bool      `json:"running"`
}

// handleHealth handles GET /api/health
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	health := HealthResponse{
		Status:  "ok",
		Time:    time.Now(),
		Running: s.manager.IsRunning(),
	}

	if !health.Running {
		health.Status = "degraded"
	}

	respondJSON(w, http.StatusOK, health)
}

// handleStats handles GET /api/stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := s.manager.GetStats()
	respondJSON(w, http.StatusOK, stats)
}

// createJob creates a job from submission data.
func (s *Server) createJob(submission JobSubmission) (job.Job, error) {
	switch submission.Type {
	case "email":
		return s.createEmailJob(submission.Params)
	case "image":
		return s.createImageJob(submission.Params)
	case "report":
		return s.createReportJob(submission.Params)
	default:
		return nil, fmt.Errorf("unknown job type: %s", submission.Type)
	}
}

// createEmailJob creates an email job from parameters.
func (s *Server) createEmailJob(params map[string]interface{}) (job.Job, error) {
	from, _ := params["from"].(string)
	subject, _ := params["subject"].(string)
	body, _ := params["body"].(string)

	toInterface, ok := params["to"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("'to' must be an array of strings")
	}

	to := make([]string, len(toInterface))
	for i, v := range toInterface {
		to[i], _ = v.(string)
	}

	smtpConfig := map[string]string{
		"host": getStringParam(params, "smtp_host", "localhost"),
		"port": getStringParam(params, "smtp_port", "1025"),
		"user": getStringParam(params, "smtp_user", ""),
		"pass": getStringParam(params, "smtp_pass", ""),
	}

	emailJob := job.NewEmailJob(from, to, subject, body, smtpConfig)
	
	if err := emailJob.Validate(); err != nil {
		return nil, fmt.Errorf("invalid email job: %w", err)
	}

	return emailJob, nil
}

// createImageJob creates an image job from parameters.
func (s *Server) createImageJob(params map[string]interface{}) (job.Job, error) {
	inputPath, _ := params["input_path"].(string)
	outputPath, _ := params["output_path"].(string)
	operationStr, _ := params["operation"].(string)
	operation := job.ImageOperation(operationStr)

	imageJob := job.NewImageJob(inputPath, outputPath, operation, params)
	
	if err := imageJob.Validate(); err != nil {
		return nil, fmt.Errorf("invalid image job: %w", err)
	}

	return imageJob, nil
}

// createReportJob creates a report job from parameters.
func (s *Server) createReportJob(params map[string]interface{}) (job.Job, error) {
	title, _ := params["title"].(string)
	outputPath, _ := params["output_path"].(string)
	formatStr, _ := params["format"].(string)
	format := job.ReportFormat(formatStr)

	headersInterface, ok := params["headers"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("'headers' must be an array of strings")
	}

	headers := make([]string, len(headersInterface))
	for i, v := range headersInterface {
		headers[i], _ = v.(string)
	}

	dataInterface, ok := params["data"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("'data' must be an array of arrays")
	}

	data := make([][]string, len(dataInterface))
	for i, rowInterface := range dataInterface {
		rowArr, ok := rowInterface.([]interface{})
		if !ok {
			continue
		}
		data[i] = make([]string, len(rowArr))
		for j, cell := range rowArr {
			data[i][j] = fmt.Sprintf("%v", cell)
		}
	}

	reportJob := job.NewReportJob(title, headers, data, outputPath, format)
	
	if err := reportJob.Validate(); err != nil {
		return nil, fmt.Errorf("invalid report job: %w", err)
	}

	return reportJob, nil
}

// ErrorResponse represents an error response.
type ErrorResponse struct {
	Error   string    `json:"error"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

// respondJSON writes a JSON response.
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// respondError writes an error response.
func respondError(w http.ResponseWriter, status int, message string) {
	response := ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
		Time:    time.Now(),
	}
	respondJSON(w, status, response)
}

// getStringParam gets a string parameter with a default value.
func getStringParam(params map[string]interface{}, key, defaultValue string) string {
	if val, ok := params[key].(string); ok {
		return val
	}
	return defaultValue
}

// Router returns the server's router (useful for testing).
func (s *Server) Router() *mux.Router {
	return s.router
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	server := &http.Server{
		Addr:         s.config.Address,
		Handler:      s.router,
		ReadTimeout:  s.config.Timeout,
		WriteTimeout: s.config.Timeout,
	}

	return server.ListenAndServe()
}

