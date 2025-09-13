package main

import (
	"fmt"
	"hertzframe/framework/mail"
)

// Example: How to use the HertzFrame Mail Service
func main() {
	fmt.Println("HertzFrame Mail Service Examples")
	fmt.Println("================================")

	// Note: In a real application, the mail service would be initialized
	// by the MailServiceProvider during application bootstrap.
	// This example shows the usage patterns.

	// Example 1: Simple Email
	fmt.Println("\n1. Simple Email:")
	example1()

	// Example 2: HTML Email
	fmt.Println("\n2. HTML Email:")
	example2()

	// Example 3: Email with Attachments
	fmt.Println("\n3. Email with Attachments:")
	example3()

	// Example 4: Bulk Email
	fmt.Println("\n4. Bulk Email:")
	example4()

	// Example 5: Using Predefined Templates
	fmt.Println("\n5. Predefined Templates:")
	example5()

	// Example 6: Email with Priority and Headers
	fmt.Println("\n6. Priority and Custom Headers:")
	example6()
}

// Example 1: Send a simple plain text email
func example1() {
	message := mail.NewMessage().
		SetTo("user@example.com").
		SetSubject("Welcome to HertzFrame!").
		SetBody("Hello! Thank you for joining our platform. We're excited to have you on board!")

	fmt.Printf("📧 Created simple email to: %s\n", message.To[0])
	fmt.Printf("   Subject: %s\n", message.Subject)
	fmt.Printf("   Body length: %d characters\n", len(message.Body))

	// In real application: mail.Send(message)
	fmt.Println("   ✅ Ready to send!")
}

// Example 2: Send HTML email with plain text fallback
func example2() {
	message := mail.NewMessage().
		SetTo("user@example.com").
		SetSubject("Welcome to HertzFrame - HTML Version").
		SetBody("Hello! Thank you for joining our platform.").
		SetHTMLBody(`
			<html>
			<body style="font-family: Arial, sans-serif;">
				<div style="max-width: 600px; margin: 0 auto;">
					<h1 style="color: #333;">Welcome to HertzFrame!</h1>
					<p>Hello there!</p>
					<p>Thank you for joining our platform. We're excited to have you on board!</p>
					<div style="margin: 20px 0;">
						<a href="https://example.com/getting-started" 
						   style="background-color: #007bff; color: white; padding: 12px 24px; 
						          text-decoration: none; border-radius: 5px;">
							Get Started
						</a>
					</div>
					<p>Best regards,<br>The HertzFrame Team</p>
				</div>
			</body>
			</html>
		`)

	fmt.Printf("📧 Created HTML email to: %s\n", message.To[0])
	fmt.Printf("   Subject: %s\n", message.Subject)
	fmt.Printf("   Has plain text: %t\n", message.Body != "")
	fmt.Printf("   Has HTML: %t\n", message.HTMLBody != "")
	fmt.Println("   ✅ Ready to send!")
}

// Example 3: Email with attachments
func example3() {
	// Simulate file content
	pdfContent := []byte("PDF file content would be here...")
	imageContent := []byte("Image file content would be here...")

	message := mail.NewMessage().
		SetTo("user@example.com").
		SetSubject("Documents Attached").
		SetBody("Please find the attached documents.").
		AddAttachment("welcome-guide.pdf", "application/pdf", pdfContent).
		AddAttachment("logo.png", "image/png", imageContent)

	fmt.Printf("📧 Created email with attachments to: %s\n", message.To[0])
	fmt.Printf("   Subject: %s\n", message.Subject)
	fmt.Printf("   Attachments: %d\n", len(message.Attachments))
	for i, att := range message.Attachments {
		fmt.Printf("     %d. %s (%s) - %d bytes\n", i+1, att.Name, att.ContentType, len(att.Content))
	}
	fmt.Println("   ✅ Ready to send!")
}

// Example 4: Bulk email to multiple recipients
func example4() {
	message := mail.NewMessage().
		SetTo("user1@example.com", "user2@example.com", "user3@example.com").
		SetCc("manager@example.com").
		SetBcc("admin@example.com").
		SetSubject("Monthly Newsletter - March 2024").
		SetHTMLBody(`
			<html>
			<body>
				<h2>Monthly Newsletter</h2>
				<h3>What's New This Month</h3>
				<ul>
					<li>New email service launched</li>
					<li>Performance improvements</li>
					<li>Bug fixes and enhancements</li>
				</ul>
				<p>Thank you for being part of our community!</p>
			</body>
			</html>
		`)

	fmt.Printf("📧 Created bulk email\n")
	fmt.Printf("   Subject: %s\n", message.Subject)
	fmt.Printf("   To recipients: %d (%v)\n", len(message.To), message.To)
	fmt.Printf("   Cc recipients: %d (%v)\n", len(message.Cc), message.Cc)
	fmt.Printf("   Bcc recipients: %d (%v)\n", len(message.Bcc), message.Bcc)
	fmt.Printf("   Total recipients: %d\n", len(message.To)+len(message.Cc)+len(message.Bcc))
	fmt.Println("   ✅ Ready to send!")
}

// Example 5: Using predefined email templates
func example5() {
	fmt.Println("📧 Predefined templates:")

	// Welcome email template
	fmt.Println("   Welcome Email:")
	fmt.Println("     To: newuser@example.com")
	fmt.Println("     Name: John Doe")
	fmt.Println("     Template: Pre-built welcome message with HTML")
	// In real app: mail.SendWelcomeEmail("newuser@example.com", "John Doe")

	// Password reset email template
	fmt.Println("   Password Reset Email:")
	fmt.Println("     To: user@example.com")
	fmt.Println("     Token: reset-token-abc123")
	fmt.Println("     Template: Pre-built reset link with security notice")
	// In real app: mail.SendPasswordResetEmail("user@example.com", "reset-token-abc123")

	// Notification email template
	fmt.Println("   Notification Email:")
	fmt.Println("     To: user@example.com")
	fmt.Println("     Title: Account Updated")
	fmt.Println("     Content: Your profile has been successfully updated.")
	// In real app: mail.SendNotificationEmail("user@example.com", "Account Updated", "Your profile has been updated.")

	fmt.Println("   ✅ All templates ready to use!")
}

// Example 6: Email with priority and custom headers
func example6() {
	message := mail.NewMessage().
		SetTo("urgent@example.com").
		SetSubject("🚨 URGENT: System Alert").
		SetBody("This is an urgent system notification that requires immediate attention.").
		SetPriority(1). // High priority
		AddHeader("X-Priority", "1").
		AddHeader("X-MSMail-Priority", "High").
		AddHeader("Reply-To", "alerts@example.com").
		AddHeader("X-Auto-Response-Suppress", "All")

	fmt.Printf("📧 Created high-priority email to: %s\n", message.To[0])
	fmt.Printf("   Subject: %s\n", message.Subject)
	fmt.Printf("   Priority: %d (1=High, 3=Normal, 5=Low)\n", message.Priority)
	fmt.Printf("   Custom headers: %d\n", len(message.Headers))
	for key, value := range message.Headers {
		fmt.Printf("     %s: %s\n", key, value)
	}
	fmt.Println("   ✅ Ready to send!")
}
