package mail

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
	"time"
)

// Mailer interface defines methods for sending emails
type Mailer interface {
	Send(message *Message) error
	Queue(message *Message) error
}

// Message represents an email message
type Message struct {
	To          []string          `json:"to"`
	Cc          []string          `json:"cc"`
	Bcc         []string          `json:"bcc"`
	From        string            `json:"from"`
	FromName    string            `json:"from_name"`
	Subject     string            `json:"subject"`
	Body        string            `json:"body"`
	HTMLBody    string            `json:"html_body"`
	Attachments []Attachment      `json:"attachments"`
	Headers     map[string]string `json:"headers"`
	Priority    int               `json:"priority"` // 1=High, 3=Normal, 5=Low
}

// Attachment represents an email attachment
type Attachment struct {
	Name        string `json:"name"`
	Content     []byte `json:"content"`
	ContentType string `json:"content_type"`
}

// NewMessage creates a new email message
func NewMessage() *Message {
	return &Message{
		To:          make([]string, 0),
		Cc:          make([]string, 0),
		Bcc:         make([]string, 0),
		Headers:     make(map[string]string),
		Priority:    3, // Normal priority
		Attachments: make([]Attachment, 0),
	}
}

// SetTo sets the To recipients
func (m *Message) SetTo(recipients ...string) *Message {
	m.To = recipients
	return m
}

// AddTo adds To recipients
func (m *Message) AddTo(recipients ...string) *Message {
	m.To = append(m.To, recipients...)
	return m
}

// SetCc sets the Cc recipients
func (m *Message) SetCc(recipients ...string) *Message {
	m.Cc = recipients
	return m
}

// SetBcc sets the Bcc recipients
func (m *Message) SetBcc(recipients ...string) *Message {
	m.Bcc = recipients
	return m
}

// SetFrom sets the sender
func (m *Message) SetFrom(email, name string) *Message {
	m.From = email
	m.FromName = name
	return m
}

// SetSubject sets the email subject
func (m *Message) SetSubject(subject string) *Message {
	m.Subject = subject
	return m
}

// SetBody sets the plain text body
func (m *Message) SetBody(body string) *Message {
	m.Body = body
	return m
}

// SetHTMLBody sets the HTML body
func (m *Message) SetHTMLBody(htmlBody string) *Message {
	m.HTMLBody = htmlBody
	return m
}

// AddAttachment adds an attachment
func (m *Message) AddAttachment(name, contentType string, content []byte) *Message {
	m.Attachments = append(m.Attachments, Attachment{
		Name:        name,
		Content:     content,
		ContentType: contentType,
	})
	return m
}

// SetPriority sets the email priority
func (m *Message) SetPriority(priority int) *Message {
	m.Priority = priority
	return m
}

// AddHeader adds a custom header
func (m *Message) AddHeader(key, value string) *Message {
	m.Headers[key] = value
	return m
}

// SMTPConfig holds SMTP configuration
type SMTPConfig struct {
	Host       string
	Port       int
	Username   string
	Password   string
	Encryption string // tls, ssl, none
	FromEmail  string
	FromName   string
}

// SMTPMailer implements SMTP email sending
type SMTPMailer struct {
	config *SMTPConfig
}

// NewSMTPMailer creates a new SMTP mailer
func NewSMTPMailer(config *SMTPConfig) *SMTPMailer {
	return &SMTPMailer{
		config: config,
	}
}

// Send sends an email via SMTP
func (s *SMTPMailer) Send(message *Message) error {
	// Set default from if not provided
	if message.From == "" {
		message.From = s.config.FromEmail
	}
	if message.FromName == "" {
		message.FromName = s.config.FromName
	}

	// Build email content
	emailBody := s.buildEmailBody(message)

	// Setup authentication
	auth := smtp.PlainAuth("", s.config.Username, s.config.Password, s.config.Host)

	// Get all recipients
	recipients := append(message.To, message.Cc...)
	recipients = append(recipients, message.Bcc...)

	// Send email based on encryption type
	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)

	switch strings.ToLower(s.config.Encryption) {
	case "tls":
		return s.sendWithTLS(addr, auth, message.From, recipients, emailBody)
	case "ssl":
		return s.sendWithSSL(addr, auth, message.From, recipients, emailBody)
	default:
		return smtp.SendMail(addr, auth, message.From, recipients, []byte(emailBody))
	}
}

// Queue queues an email for background sending
func (s *SMTPMailer) Queue(message *Message) error {
	// This would integrate with the queue system
	// For now, we'll send immediately
	return s.Send(message)
}

// sendWithTLS sends email with TLS encryption
func (s *SMTPMailer) sendWithTLS(addr string, auth smtp.Auth, from string, to []string, body string) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer client.Close()

	if err = client.StartTLS(&tls.Config{ServerName: s.config.Host}); err != nil {
		return err
	}

	if err = client.Auth(auth); err != nil {
		return err
	}

	if err = client.Mail(from); err != nil {
		return err
	}

	for _, recipient := range to {
		if err = client.Rcpt(recipient); err != nil {
			return err
		}
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}

	_, err = writer.Write([]byte(body))
	if err != nil {
		return err
	}

	err = writer.Close()
	if err != nil {
		return err
	}

	return client.Quit()
}

// sendWithSSL sends email with SSL encryption
func (s *SMTPMailer) sendWithSSL(addr string, auth smtp.Auth, from string, to []string, body string) error {
	tlsConfig := &tls.Config{
		ServerName: s.config.Host,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return err
	}

	client, err := smtp.NewClient(conn, s.config.Host)
	if err != nil {
		return err
	}
	defer client.Close()

	if err = client.Auth(auth); err != nil {
		return err
	}

	if err = client.Mail(from); err != nil {
		return err
	}

	for _, recipient := range to {
		if err = client.Rcpt(recipient); err != nil {
			return err
		}
	}

	writer, err := client.Data()
	if err != nil {
		return err
	}

	_, err = writer.Write([]byte(body))
	if err != nil {
		return err
	}

	err = writer.Close()
	if err != nil {
		return err
	}

	return client.Quit()
}

// buildEmailBody builds the complete email body with headers
func (s *SMTPMailer) buildEmailBody(message *Message) string {
	var body strings.Builder

	// Headers
	body.WriteString(fmt.Sprintf("From: %s <%s>\r\n", message.FromName, message.From))
	body.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(message.To, ", ")))

	if len(message.Cc) > 0 {
		body.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(message.Cc, ", ")))
	}

	body.WriteString(fmt.Sprintf("Subject: %s\r\n", message.Subject))
	body.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))
	body.WriteString("MIME-Version: 1.0\r\n")

	// Priority header
	if message.Priority != 3 {
		switch message.Priority {
		case 1:
			body.WriteString("X-Priority: 1 (Highest)\r\n")
			body.WriteString("X-MSMail-Priority: High\r\n")
		case 2:
			body.WriteString("X-Priority: 2 (High)\r\n")
			body.WriteString("X-MSMail-Priority: High\r\n")
		case 4:
			body.WriteString("X-Priority: 4 (Low)\r\n")
			body.WriteString("X-MSMail-Priority: Low\r\n")
		case 5:
			body.WriteString("X-Priority: 5 (Lowest)\r\n")
			body.WriteString("X-MSMail-Priority: Low\r\n")
		}
	}

	// Custom headers
	for key, value := range message.Headers {
		body.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	// Content type
	if message.HTMLBody != "" && message.Body != "" {
		// Multipart alternative
		boundary := fmt.Sprintf("boundary_%d", time.Now().Unix())
		body.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n", boundary))
		body.WriteString("\r\n")

		// Plain text part
		body.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		body.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
		body.WriteString("\r\n")
		body.WriteString(message.Body)
		body.WriteString("\r\n\r\n")

		// HTML part
		body.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		body.WriteString("Content-Type: text/html; charset=utf-8\r\n")
		body.WriteString("\r\n")
		body.WriteString(message.HTMLBody)
		body.WriteString("\r\n\r\n")

		body.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else if message.HTMLBody != "" {
		body.WriteString("Content-Type: text/html; charset=utf-8\r\n")
		body.WriteString("\r\n")
		body.WriteString(message.HTMLBody)
	} else {
		body.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
		body.WriteString("\r\n")
		body.WriteString(message.Body)
	}

	return body.String()
}
