package job

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"
)

// ReportFormat represents the output format for the report.
type ReportFormat string

const (
	FormatCSV ReportFormat = "csv"
	FormatPDF ReportFormat = "pdf"
)

// ReportJob represents a job that generates reports from data.
// It supports CSV and PDF output formats.
type ReportJob struct {
	BaseJob
	Title      string          `json:"title"`
	Headers    []string        `json:"headers"`
	Data       [][]string      `json:"data"`
	OutputPath string          `json:"output_path"`
	Format     ReportFormat    `json:"format"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// NewReportJob creates a new report generation job.
func NewReportJob(title string, headers []string, data [][]string, outputPath string, format ReportFormat) *ReportJob {
	return &ReportJob{
		BaseJob: BaseJob{
			JobID:     uuid.New().String(),
			JobType:   "report",
			CreatedTS: time.Now(),
		},
		Title:      title,
		Headers:    headers,
		Data:       data,
		OutputPath: outputPath,
		Format:     format,
		Metadata:   make(map[string]string),
	}
}

// Execute generates the report in the specified format.
func (r *ReportJob) Execute(ctx context.Context) error {
	// Check if context is already cancelled
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(r.OutputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Generate report based on format
	switch r.Format {
	case FormatCSV:
		return r.generateCSV(ctx)
	case FormatPDF:
		return r.generatePDF(ctx)
	default:
		return fmt.Errorf("unsupported format: %s", r.Format)
	}
}

// generateCSV creates a CSV report.
func (r *ReportJob) generateCSV(ctx context.Context) error {
	// Create output file
	file, err := os.Create(r.OutputPath)
	if err != nil {
		return fmt.Errorf("failed to create CSV file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write headers
	if err := writer.Write(r.Headers); err != nil {
		return fmt.Errorf("failed to write headers: %w", err)
	}

	// Write data rows
	for _, row := range r.Data {
		// Check context periodically
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err := writer.Write(row); err != nil {
			return fmt.Errorf("failed to write row: %w", err)
		}
	}

	return nil
}

// generatePDF creates a PDF report.
func (r *ReportJob) generatePDF(ctx context.Context) error {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Add title
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 10, r.Title)
	pdf.Ln(12)

	// Add metadata if present
	if len(r.Metadata) > 0 {
		pdf.SetFont("Arial", "", 10)
		for key, value := range r.Metadata {
			pdf.Cell(0, 6, fmt.Sprintf("%s: %s", key, value))
			pdf.Ln(6)
		}
		pdf.Ln(4)
	}

	// Add generation timestamp
	pdf.SetFont("Arial", "I", 9)
	pdf.Cell(0, 6, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04:05")))
	pdf.Ln(10)

	// Calculate column widths
	pageWidth := 190.0 // A4 width minus margins
	colCount := len(r.Headers)
	if colCount == 0 {
		return fmt.Errorf("no headers provided")
	}
	colWidth := pageWidth / float64(colCount)

	// Add table headers
	pdf.SetFont("Arial", "B", 11)
	pdf.SetFillColor(220, 220, 220)
	for _, header := range r.Headers {
		pdf.CellFormat(colWidth, 8, header, "1", 0, "C", true, 0, "")
	}
	pdf.Ln(-1)

	// Add table data
	pdf.SetFont("Arial", "", 10)
	pdf.SetFillColor(255, 255, 255)
	for i, row := range r.Data {
		// Check context periodically
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Alternate row colors
		if i%2 == 0 {
			pdf.SetFillColor(245, 245, 245)
		} else {
			pdf.SetFillColor(255, 255, 255)
		}

		// Ensure row has same number of columns as headers
		for j := 0; j < colCount; j++ {
			value := ""
			if j < len(row) {
				value = row[j]
			}
			pdf.CellFormat(colWidth, 7, value, "1", 0, "L", true, 0, "")
		}
		pdf.Ln(-1)
	}

	// Save PDF
	if err := pdf.OutputFileAndClose(r.OutputPath); err != nil {
		return fmt.Errorf("failed to save PDF: %w", err)
	}

	return nil
}

// Validate checks if the report job has valid parameters.
func (r *ReportJob) Validate() error {
	if r.Title == "" {
		return fmt.Errorf("title is required")
	}
	if len(r.Headers) == 0 {
		return fmt.Errorf("headers are required")
	}
	if r.OutputPath == "" {
		return fmt.Errorf("output path is required")
	}
	if r.Format != FormatCSV && r.Format != FormatPDF {
		return fmt.Errorf("invalid format: %s (must be csv or pdf)", r.Format)
	}
	// Validate data rows have consistent column count
	for i, row := range r.Data {
		if len(row) > len(r.Headers) {
			return fmt.Errorf("row %d has more columns than headers", i)
		}
	}
	return nil
}

