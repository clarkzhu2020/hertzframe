package jobs

import (
	"fmt"

	"hertzframe/framework/mail"
	"hertzframe/framework/queue"
)

// SendEmailJob handles sending emails in the background
type SendEmailJob struct {
	*queue.BaseJob
	To       string `json:"to"`
	Subject  string `json:"subject"`
	Body     string `json:"body"`
	HTMLBody string `json:"html_body,omitempty"`
	Priority int    `json:"priority,omitempty"`
}

// NewSendEmailJob creates a new send email job
func NewSendEmailJob(to, subject, body string) *SendEmailJob {
	return &SendEmailJob{
		BaseJob: queue.NewBaseJob("SendEmailJob", "emails"),
		To:      to,
		Subject: subject,
		Body:    body,
	}
}

// NewSendHTMLEmailJob creates a new send HTML email job
func NewSendHTMLEmailJob(to, subject, body, htmlBody string, priority int) *SendEmailJob {
	return &SendEmailJob{
		BaseJob:  queue.NewBaseJob("SendEmailJob", "emails"),
		To:       to,
		Subject:  subject,
		Body:     body,
		HTMLBody: htmlBody,
		Priority: priority,
	}
}

// Handle processes the email sending job
func (job *SendEmailJob) Handle() error {
	fmt.Printf("📧 Processing email job for: %s\n", job.To)
	fmt.Printf("   Subject: %s\n", job.Subject)

	// Create email message
	message := mail.NewMessage().
		SetTo(job.To).
		SetSubject(job.Subject).
		SetBody(job.Body)

	// Set HTML body if provided
	if job.HTMLBody != "" {
		message.SetHTMLBody(job.HTMLBody)
	}

	// Set priority if provided
	if job.Priority > 0 {
		message.SetPriority(job.Priority)
	}

	// Send email using mail service
	if err := mail.Send(message); err != nil {
		fmt.Printf("❌ Failed to send email to: %s - %v\n", job.To, err)
		return err
	}

	fmt.Printf("✅ Email sent successfully to: %s\n", job.To)
	return nil
}
