package providers

import (
	"fmt"
	"hertzframe/framework/config"
	"hertzframe/framework/mail"
	"strconv"
)

// MailServiceProvider provides mail services
type MailServiceProvider struct {
	config *config.Config
}

// NewMailServiceProvider creates a new mail service provider
func NewMailServiceProvider() *MailServiceProvider {
	return &MailServiceProvider{
		config: config.GetInstance(),
	}
}

// Register registers mail services
func (msp *MailServiceProvider) Register() error {
	// Create SMTP configuration from config
	smtpConfig := &mail.SMTPConfig{
		Host: msp.config.GetString("mail.host"),
		Port: func() int {
			port, err := strconv.Atoi(msp.config.GetString("mail.port"))
			if err != nil {
				return 587 // Default SMTP port
			}
			return port
		}(),
		Username:   msp.config.GetString("mail.username"),
		Password:   msp.config.GetString("mail.password"),
		Encryption: msp.config.GetString("mail.encryption"),
		FromEmail:  msp.config.GetString("mail.from.address"),
		FromName:   msp.config.GetString("mail.from.name"),
	}

	// Create SMTP mailer instance
	mailer := mail.NewSMTPMailer(smtpConfig)

	// Initialize the mail system with the mailer
	mail.Initialize(mailer)

	return nil
}

// Boot boots the mail service provider
func (msp *MailServiceProvider) Boot() error {
	fmt.Println("Mail service provider booted successfully")
	return nil
}
