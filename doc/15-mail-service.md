# Mail Service Guide

The HertzFrame Mail Service provides a powerful and flexible email system built on SMTP with support for HTML emails, attachments, bulk sending, and queue integration.

## Table of Contents
- [Configuration](#configuration)
- [Basic Usage](#basic-usage)
- [Advanced Features](#advanced-features)
- [API Endpoints](#api-endpoints)
- [Queue Integration](#queue-integration)
- [Testing](#testing)
- [Troubleshooting](#troubleshooting)

## Configuration

### Environment Variables

Configure your mail settings in the `.env` file:

```bash
# Mail Configuration
MAIL_MAILER=smtp
MAIL_HOST=smtp.mailtrap.io
MAIL_PORT=2525
MAIL_USERNAME=your_username
MAIL_PASSWORD=your_password
MAIL_ENCRYPTION=tls
MAIL_FROM_ADDRESS=hello@example.com
MAIL_FROM_NAME=HertzFrame
```

### Supported Mail Providers

The service works with any SMTP provider:

- **Mailtrap** (Development): smtp.mailtrap.io:2525
- **Gmail**: smtp.gmail.com:587 (TLS) or smtp.gmail.com:465 (SSL)
- **SendGrid**: smtp.sendgrid.net:587
- **Mailgun**: smtp.mailgun.org:587
- **Amazon SES**: email-smtp.region.amazonaws.com:587

### Encryption Types

- `tls`: STARTTLS encryption (recommended for port 587)
- `ssl`: SSL/TLS encryption (for port 465)
- `none`: No encryption (not recommended for production)

## Basic Usage

### 1. Import the Mail Package

```go
import "hertzframe/framework/mail"
```

### 2. Send a Simple Email

```go
func sendSimpleEmail() error {
    message := mail.NewMessage().
        SetTo("user@example.com").
        SetSubject("Welcome to HertzFrame").
        SetBody("Hello! Welcome to our platform.")

    return mail.Send(message)
}
```

### 3. Send HTML Email

```go
func sendHTMLEmail() error {
    message := mail.NewMessage().
        SetTo("user@example.com").
        SetSubject("Welcome to HertzFrame").
        SetBody("Hello! Welcome to our platform.").
        SetHTMLBody(`
            <html>
            <body>
                <h1>Welcome to HertzFrame!</h1>
                <p>Thank you for joining our platform.</p>
                <a href="https://example.com">Get Started</a>
            </body>
            </html>
        `)

    return mail.Send(message)
}
```

### 4. Send Email with Multiple Recipients

```go
func sendBulkEmail() error {
    message := mail.NewMessage().
        SetTo("user1@example.com", "user2@example.com").
        SetCc("manager@example.com").
        SetBcc("admin@example.com").
        SetSubject("Monthly Newsletter").
        SetHTMLBody("<h1>Newsletter Content</h1>")

    return mail.Send(message)
}
```

## Advanced Features

### 1. Email with Attachments

```go
func sendEmailWithAttachment() error {
    // Read file content
    content, err := os.ReadFile("document.pdf")
    if err != nil {
        return err
    }

    message := mail.NewMessage().
        SetTo("user@example.com").
        SetSubject("Document Attached").
        SetBody("Please find the attached document.").
        AddAttachment("document.pdf", "application/pdf", content)

    return mail.Send(message)
}
```

### 2. Set Email Priority

```go
func sendHighPriorityEmail() error {
    message := mail.NewMessage().
        SetTo("urgent@example.com").
        SetSubject("Urgent: System Alert").
        SetBody("This is an urgent system notification.").
        SetPriority(1) // 1=High, 3=Normal, 5=Low

    return mail.Send(message)
}
```

### 3. Custom Headers

```go
func sendEmailWithHeaders() error {
    message := mail.NewMessage().
        SetTo("user@example.com").
        SetSubject("Custom Email").
        SetBody("Email with custom headers.").
        AddHeader("X-Custom-Header", "CustomValue").
        AddHeader("Reply-To", "noreply@example.com")

    return mail.Send(message)
}
```

### 4. Using Predefined Templates

```go
// Send welcome email
err := mail.SendWelcomeEmail("newuser@example.com", "John Doe")

// Send password reset email  
err := mail.SendPasswordResetEmail("user@example.com", "reset-token-123")

// Send notification email
err := mail.SendNotificationEmail("user@example.com", "Account Update", "Your account has been updated.")
```

## API Endpoints

The framework provides REST API endpoints for sending emails:

### Send Basic Email
```bash
POST /api/v1/mail/send
Content-Type: application/json

{
    "to": "user@example.com",
    "subject": "Test Email",
    "body": "This is a test email."
}
```

### Send HTML Email
```bash
POST /api/v1/mail/send-html
Content-Type: application/json

{
    "to": "user@example.com", 
    "subject": "HTML Email",
    "body": "Plain text version",
    "html_body": "<h1>HTML Version</h1>",
    "priority": 1
}
```

### Send Email with Attachment
```bash
POST /api/v1/mail/send-attachment
Content-Type: multipart/form-data

to: user@example.com
subject: File Attached
body: Please find attached file
attachments: [file1.pdf, file2.jpg]
```

### Send Bulk Email
```bash
POST /api/v1/mail/send-bulk
Content-Type: application/json

{
    "to": ["user1@example.com", "user2@example.com"],
    "cc": ["manager@example.com"],
    "subject": "Bulk Email",
    "html_body": "<h1>Newsletter</h1>"
}
```

### Send Welcome Email
```bash
POST /api/v1/mail/welcome
Content-Type: application/json

{
    "email": "newuser@example.com",
    "name": "John Doe"
}
```

### Test Mail Connection
```bash
POST /api/v1/mail/test
Content-Type: application/json

{
    "test_email": "admin@example.com"
}
```

## Queue Integration

### 1. Queue an Email

```go
// Queue email for background sending
message := mail.NewMessage().
    SetTo("user@example.com").
    SetSubject("Queued Email").
    SetBody("This email was sent via queue.")

err := mail.Queue(message)
```

### 2. Using Email Jobs

```go
import "hertzframe/app/jobs"

// Create and dispatch email job
emailJob := jobs.NewSendEmailJob(
    "user@example.com",
    "Background Email", 
    "This email is processed in background."
)

err := queue.Dispatch(emailJob)

// For HTML emails
htmlEmailJob := jobs.NewSendHTMLEmailJob(
    "user@example.com",
    "HTML Background Email",
    "Plain text version",
    "<h1>HTML Version</h1>",
    1, // High priority
)

err := queue.Dispatch(htmlEmailJob)
```

### 3. Queue via API

```bash
POST /api/v1/mail/queue
Content-Type: application/json

{
    "to": "user@example.com",
    "subject": "Queued Email",
    "body": "This will be sent in background",
    "delay": 60
}
```

## Controller Usage

### In Your Controllers

```go
package controllers

import (
    "hertzframe/framework/mail"
    happ "github.com/cloudwego/hertz/pkg/app"
)

type UserController struct{}

func (uc *UserController) Register(ctx context.Context, c *happ.RequestContext) {
    // ... user registration logic ...

    // Send welcome email
    err := mail.SendWelcomeEmail(user.Email, user.Name)
    if err != nil {
        // Log error but don't fail registration
        fmt.Printf("Failed to send welcome email: %v\n", err)
    }

    c.JSON(200, utils.H{"message": "User registered successfully"})
}

func (uc *UserController) ForgotPassword(ctx context.Context, c *happ.RequestContext) {
    // ... generate reset token ...

    // Send password reset email
    err := mail.SendPasswordResetEmail(user.Email, resetToken)
    if err != nil {
        c.JSON(500, utils.H{"error": "Failed to send reset email"})
        return
    }

    c.JSON(200, utils.H{"message": "Password reset email sent"})
}
```

## Testing

### 1. Test Configuration

For development, use Mailtrap or MailHog:

```bash
# Mailtrap (recommended for development)
MAIL_HOST=smtp.mailtrap.io
MAIL_PORT=2525
MAIL_USERNAME=your_mailtrap_username
MAIL_PASSWORD=your_mailtrap_password

# MailHog (local testing)
MAIL_HOST=localhost
MAIL_PORT=1025
MAIL_USERNAME=
MAIL_PASSWORD=
MAIL_ENCRYPTION=none
```

### 2. Test Connection

```bash
# Test mail connection
curl -X POST http://localhost:8888/api/v1/mail/test \
  -H "Content-Type: application/json" \
  -d '{
    "test_email": "admin@example.com"
  }'
```

### 3. Unit Testing

```go
func TestEmailSending(t *testing.T) {
    // Mock mailer for testing
    mockMailer := &MockMailer{}
    mail.Initialize(mockMailer)

    message := mail.NewMessage().
        SetTo("test@example.com").
        SetSubject("Test").
        SetBody("Test body")

    err := mail.Send(message)
    assert.NoError(t, err)
    assert.True(t, mockMailer.WasCalled)
}
```

## Troubleshooting

### Common Issues

1. **Authentication Failed**
   - Check username/password
   - For Gmail, use App Passwords instead of account password
   - Verify SMTP settings with your provider

2. **Connection Timeout**
   - Check firewall settings
   - Verify host and port
   - Try different encryption methods

3. **TLS/SSL Errors**
   - Use `tls` for port 587
   - Use `ssl` for port 465
   - Check if your provider requires specific encryption

4. **Email Not Delivered**
   - Check spam folder
   - Verify sender reputation
   - Check email logs for bounce messages

### Debug Mode

Enable debug mode to see detailed SMTP communication:

```bash
# In .env file
APP_DEBUG=true
LOG_LEVEL=debug
```

### Example Configurations

#### Gmail
```bash
MAIL_HOST=smtp.gmail.com
MAIL_PORT=587
MAIL_USERNAME=your-email@gmail.com
MAIL_PASSWORD=your-app-password  # Use App Password
MAIL_ENCRYPTION=tls
```

#### SendGrid
```bash
MAIL_HOST=smtp.sendgrid.net
MAIL_PORT=587
MAIL_USERNAME=apikey
MAIL_PASSWORD=your-sendgrid-api-key
MAIL_ENCRYPTION=tls
```

#### Mailgun
```bash
MAIL_HOST=smtp.mailgun.org
MAIL_PORT=587
MAIL_USERNAME=your-mailgun-username
MAIL_PASSWORD=your-mailgun-password
MAIL_ENCRYPTION=tls
```

## Best Practices

1. **Always use queues for bulk emails** to avoid blocking requests
2. **Set appropriate priorities** for different email types
3. **Use HTML and plain text** versions for better compatibility
4. **Validate email addresses** before sending
5. **Handle failures gracefully** and implement retry logic
6. **Use environment-specific configurations** (dev/staging/prod)
7. **Monitor email delivery rates** and bounce handling
8. **Implement unsubscribe mechanisms** for newsletters
9. **Keep email templates in separate files** for better maintenance
10. **Log email activities** for audit trails

---

The HertzFrame Mail Service provides a complete solution for all your email needs. Whether you're sending simple notifications or complex HTML newsletters, the service handles it all with ease and reliability.