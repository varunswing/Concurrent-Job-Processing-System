package job

import (
	"context"
	"fmt"
	"net/smtp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// EmailJob represents a job that sends an email.
// It uses SMTP to deliver emails with customizable recipients, subject, and body.
type EmailJob struct {
	BaseJob
	From        string   `json:"from"`
	To          []string `json:"to"`
	Subject     string   `json:"subject"`
	Body        string   `json:"body"`
	SMTPHost    string   `json:"smtp_host"`
	SMTPPort    string   `json:"smtp_port"`
	SMTPUser    string   `json:"smtp_user,omitempty"`
	SMTPPass    string   `json:"smtp_pass,omitempty"`
}

// NewEmailJob creates a new email job with the given parameters.
func NewEmailJob(from string, to []string, subject, body string, smtpConfig map[string]string) *EmailJob {
	return &EmailJob{
		BaseJob: BaseJob{
			JobID:     uuid.New().String(),
			JobType:   "email",
			CreatedTS: time.Now(),
		},
		From:     from,
		To:       to,
		Subject:  subject,
		Body:     body,
		SMTPHost: smtpConfig["host"],
		SMTPPort: smtpConfig["port"],
		SMTPUser: smtpConfig["user"],
		SMTPPass: smtpConfig["pass"],
	}
}

// Execute sends the email via SMTP.
// It respects context cancellation and returns an error if sending fails.
func (e *EmailJob) Execute(ctx context.Context) error {
	// Check if context is already cancelled
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// Build email message
	message := e.buildMessage()

	// Determine authentication
	var auth smtp.Auth
	if e.SMTPUser != "" && e.SMTPPass != "" {
		auth = smtp.PlainAuth("", e.SMTPUser, e.SMTPPass, e.SMTPHost)
	}

	// Send email with context awareness
	// Note: smtp.SendMail doesn't natively support context, so we use a goroutine
	errChan := make(chan error, 1)
	go func() {
		addr := fmt.Sprintf("%s:%s", e.SMTPHost, e.SMTPPort)
		err := smtp.SendMail(addr, auth, e.From, e.To, []byte(message))
		errChan <- err
	}()

	// Wait for either completion or context cancellation
	select {
	case <-ctx.Done():
		return fmt.Errorf("email job cancelled: %w", ctx.Err())
	case err := <-errChan:
		if err != nil {
			return fmt.Errorf("failed to send email: %w", err)
		}
		return nil
	}
}

// buildMessage constructs the RFC 822 email message.
func (e *EmailJob) buildMessage() string {
	var sb strings.Builder
	
	sb.WriteString(fmt.Sprintf("From: %s\r\n", e.From))
	sb.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(e.To, ", ")))
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", e.Subject))
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("Content-Type: text/plain; charset=\"UTF-8\"\r\n")
	sb.WriteString("\r\n")
	sb.WriteString(e.Body)
	
	return sb.String()
}

// Validate checks if the email job has valid parameters.
func (e *EmailJob) Validate() error {
	if e.From == "" {
		return fmt.Errorf("from address is required")
	}
	if len(e.To) == 0 {
		return fmt.Errorf("at least one recipient is required")
	}
	if e.Subject == "" {
		return fmt.Errorf("subject is required")
	}
	if e.SMTPHost == "" {
		return fmt.Errorf("SMTP host is required")
	}
	if e.SMTPPort == "" {
		return fmt.Errorf("SMTP port is required")
	}
	return nil
}

