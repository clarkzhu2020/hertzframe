package controllers

import (
	"context"
	"fmt"
	"hertzframe/framework/mail"
	"io"

	happ "github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

// MailController handles email-related operations
type MailController struct{}

// SendBasicEmail sends a basic email
// POST /api/v1/mail/send
func (mc *MailController) SendBasicEmail(ctx context.Context, c *happ.RequestContext) {
	// Parse request data
	var req struct {
		To      string `json:"to" binding:"required,email"`
		Subject string `json:"subject" binding:"required"`
		Body    string `json:"body" binding:"required"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Create and send email
	message := mail.NewMessage().
		SetTo(req.To).
		SetSubject(req.Subject).
		SetBody(req.Body)

	if err := mail.Send(message); err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to send email",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message": "Email sent successfully",
		"to":      req.To,
		"subject": req.Subject,
	})
}

// SendHTMLEmail sends an HTML email
// POST /api/v1/mail/send-html
func (mc *MailController) SendHTMLEmail(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		To       string `json:"to" binding:"required,email"`
		Subject  string `json:"subject" binding:"required"`
		Body     string `json:"body"`
		HTMLBody string `json:"html_body" binding:"required"`
		Priority int    `json:"priority"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Create email message
	message := mail.NewMessage().
		SetTo(req.To).
		SetSubject(req.Subject).
		SetHTMLBody(req.HTMLBody)

	// Set plain text body if provided
	if req.Body != "" {
		message.SetBody(req.Body)
	}

	// Set priority if provided
	if req.Priority > 0 {
		message.SetPriority(req.Priority)
	}

	if err := mail.Send(message); err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to send HTML email",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message": "HTML email sent successfully",
		"to":      req.To,
		"subject": req.Subject,
	})
}

// SendEmailWithAttachment sends an email with attachments
// POST /api/v1/mail/send-attachment
func (mc *MailController) SendEmailWithAttachment(ctx context.Context, c *happ.RequestContext) {
	// Parse form data
	to := string(c.FormValue("to"))
	subject := string(c.FormValue("subject"))
	body := string(c.FormValue("body"))

	if to == "" || subject == "" {
		c.JSON(400, utils.H{
			"error": "To and subject are required",
		})
		return
	}

	// Create email message
	message := mail.NewMessage().
		SetTo(to).
		SetSubject(subject).
		SetBody(body)

	// Handle file attachments
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(400, utils.H{
			"error":   "Failed to parse multipart form",
			"details": err.Error(),
		})
		return
	}

	files := form.File["attachments"]
	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			c.JSON(500, utils.H{
				"error":   fmt.Sprintf("Failed to open file %s", fileHeader.Filename),
				"details": err.Error(),
			})
			return
		}
		defer file.Close()

		// Read file content
		content, err := io.ReadAll(file)
		if err != nil {
			c.JSON(500, utils.H{
				"error":   fmt.Sprintf("Failed to read file %s", fileHeader.Filename),
				"details": err.Error(),
			})
			return
		}

		// Add attachment
		message.AddAttachment(fileHeader.Filename, fileHeader.Header.Get("Content-Type"), content)
	}

	if err := mail.Send(message); err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to send email with attachment",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":     "Email with attachments sent successfully",
		"to":          to,
		"subject":     subject,
		"attachments": len(files),
	})
}

// SendBulkEmail sends email to multiple recipients
// POST /api/v1/mail/send-bulk
func (mc *MailController) SendBulkEmail(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		To       []string `json:"to" binding:"required,min=1"`
		Cc       []string `json:"cc"`
		Bcc      []string `json:"bcc"`
		Subject  string   `json:"subject" binding:"required"`
		Body     string   `json:"body"`
		HTMLBody string   `json:"html_body"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Create email message
	message := mail.NewMessage().
		SetTo(req.To...).
		SetSubject(req.Subject)

	if len(req.Cc) > 0 {
		message.SetCc(req.Cc...)
	}

	if len(req.Bcc) > 0 {
		message.SetBcc(req.Bcc...)
	}

	if req.Body != "" {
		message.SetBody(req.Body)
	}

	if req.HTMLBody != "" {
		message.SetHTMLBody(req.HTMLBody)
	}

	if err := mail.Send(message); err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to send bulk email",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":        "Bulk email sent successfully",
		"recipients":     len(req.To),
		"cc_recipients":  len(req.Cc),
		"bcc_recipients": len(req.Bcc),
		"subject":        req.Subject,
	})
}

// SendWelcomeEmail sends a welcome email using predefined template
// POST /api/v1/mail/welcome
func (mc *MailController) SendWelcomeEmail(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		Name  string `json:"name" binding:"required"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	if err := mail.SendWelcomeEmail(req.Email, req.Name); err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to send welcome email",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message": "Welcome email sent successfully",
		"to":      req.Email,
		"name":    req.Name,
	})
}

// SendPasswordResetEmail sends a password reset email
// POST /api/v1/mail/password-reset
func (mc *MailController) SendPasswordResetEmail(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		Token string `json:"token" binding:"required"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	if err := mail.SendPasswordResetEmail(req.Email, req.Token); err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to send password reset email",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message": "Password reset email sent successfully",
		"to":      req.Email,
	})
}

// QueueEmail queues an email for background sending
// POST /api/v1/mail/queue
func (mc *MailController) QueueEmail(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		To      string `json:"to" binding:"required,email"`
		Subject string `json:"subject" binding:"required"`
		Body    string `json:"body" binding:"required"`
		Delay   int    `json:"delay"` // Delay in seconds
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Create email message
	message := mail.NewMessage().
		SetTo(req.To).
		SetSubject(req.Subject).
		SetBody(req.Body)

	// Queue the email (this would integrate with the queue system)
	if err := mail.Queue(message); err != nil {
		c.JSON(500, utils.H{
			"error":   "Failed to queue email",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message": "Email queued successfully",
		"to":      req.To,
		"subject": req.Subject,
		"delay":   req.Delay,
	})
}

// GetMailConfig returns the current mail configuration (for debugging)
// GET /api/v1/mail/config
func (mc *MailController) GetMailConfig(ctx context.Context, c *happ.RequestContext) {
	// This would typically be restricted to admin users
	c.JSON(200, utils.H{
		"message": "Mail service is configured and ready",
		"status":  "active",
		"note":    "Configuration details are hidden for security",
	})
}

// TestConnection tests the mail connection
// POST /api/v1/mail/test
func (mc *MailController) TestConnection(ctx context.Context, c *happ.RequestContext) {
	var req struct {
		TestEmail string `json:"test_email" binding:"required,email"`
	}

	if err := c.BindAndValidate(&req); err != nil {
		c.JSON(400, utils.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Send a test email
	message := mail.NewMessage().
		SetTo(req.TestEmail).
		SetSubject("HertzFrame Mail Test").
		SetBody("This is a test email from HertzFrame mail service.").
		SetHTMLBody(`
			<html>
			<body>
				<h2>HertzFrame Mail Test</h2>
				<p>This is a test email from HertzFrame mail service.</p>
				<p>If you received this email, the mail configuration is working correctly!</p>
				<p>Best regards,<br>HertzFrame Team</p>
			</body>
			</html>
		`)

	if err := mail.Send(message); err != nil {
		c.JSON(500, utils.H{
			"error":   "Mail connection test failed",
			"details": err.Error(),
		})
		return
	}

	c.JSON(200, utils.H{
		"message":    "Mail connection test successful",
		"test_email": req.TestEmail,
		"status":     "sent",
	})
}
