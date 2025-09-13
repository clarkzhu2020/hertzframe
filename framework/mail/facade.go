package mail

import (
	"fmt"
	"sync"
)

var (
	// Global mailer instance
	instance Mailer
	// Mutex for thread safety
	mutex sync.RWMutex
	// Flag to check if mail system is initialized
	initialized bool
)

// Initialize initializes the global mail instance
func Initialize(mailer Mailer) {
	mutex.Lock()
	defer mutex.Unlock()

	instance = mailer
	initialized = true
}

// GetInstance returns the global mailer instance
func GetInstance() Mailer {
	mutex.RLock()
	defer mutex.RUnlock()

	if !initialized {
		panic("Mail system not initialized. Call mail.Initialize() first.")
	}

	return instance
}

// Send sends an email using the global mailer
func Send(message *Message) error {
	return GetInstance().Send(message)
}

// Queue queues an email for background sending
func Queue(message *Message) error {
	return GetInstance().Queue(message)
}

// To creates a new message with recipients
func To(recipients ...string) *Message {
	return NewMessage().SetTo(recipients...)
}

// SendWelcomeEmail sends a welcome email to a new user
func SendWelcomeEmail(userEmail, userName string) error {
	message := NewMessage().
		SetTo(userEmail).
		SetSubject("Welcome to HertzFrame!").
		SetBody(fmt.Sprintf("Hello %s,\n\nWelcome to HertzFrame! We're excited to have you on board.\n\nBest regards,\nThe HertzFrame Team", userName)).
		SetHTMLBody(fmt.Sprintf(`
			<html>
			<body>
				<h2>Welcome to HertzFrame!</h2>
				<p>Hello <strong>%s</strong>,</p>
				<p>Welcome to HertzFrame! We're excited to have you on board.</p>
				<p>Best regards,<br>The HertzFrame Team</p>
			</body>
			</html>
		`, userName))

	return Send(message)
}

// SendPasswordResetEmail sends a password reset email
func SendPasswordResetEmail(userEmail, resetToken string) error {
	resetURL := fmt.Sprintf("https://your-app.com/reset-password?token=%s", resetToken)

	message := NewMessage().
		SetTo(userEmail).
		SetSubject("Password Reset Request").
		SetBody(fmt.Sprintf("Hello,\n\nYou requested a password reset. Click the link below to reset your password:\n\n%s\n\nIf you didn't request this, please ignore this email.\n\nBest regards,\nThe HertzFrame Team", resetURL)).
		SetHTMLBody(fmt.Sprintf(`
			<html>
			<body>
				<h2>Password Reset Request</h2>
				<p>Hello,</p>
				<p>You requested a password reset. Click the button below to reset your password:</p>
				<p><a href="%s" style="background-color: #007bff; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">Reset Password</a></p>
				<p>If you didn't request this, please ignore this email.</p>
				<p>Best regards,<br>The HertzFrame Team</p>
			</body>
			</html>
		`, resetURL))

	return Send(message)
}

// SendNotificationEmail sends a general notification email
func SendNotificationEmail(userEmail, title, content string) error {
	message := NewMessage().
		SetTo(userEmail).
		SetSubject(title).
		SetBody(content).
		SetHTMLBody(fmt.Sprintf(`
			<html>
			<body>
				<h2>%s</h2>
				<p>%s</p>
				<p>Best regards,<br>The HertzFrame Team</p>
			</body>
			</html>
		`, title, content))

	return Send(message)
}

// SendBulkEmail sends email to multiple recipients
func SendBulkEmail(recipients []string, subject, body, htmlBody string) error {
	message := NewMessage().
		SetTo(recipients...).
		SetSubject(subject).
		SetBody(body)

	if htmlBody != "" {
		message.SetHTMLBody(htmlBody)
	}

	return Send(message)
}

// SendEmailWithAttachment sends an email with attachment
func SendEmailWithAttachment(to, subject, body string, attachmentName, contentType string, attachmentContent []byte) error {
	message := NewMessage().
		SetTo(to).
		SetSubject(subject).
		SetBody(body).
		AddAttachment(attachmentName, contentType, attachmentContent)

	return Send(message)
}
