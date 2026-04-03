package helper

import (
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strconv"
	"strings"
)

type MailService struct {
	host     string
	port     int
	email    string
	password string
	name     string
}

func NewMailService() (*MailService, error) {
	host := os.Getenv("SMTP_HOST")
	email := os.Getenv("SMTP_EMAIL")
	password := os.Getenv("SMTP_AUTH_PASSWORD")
	name := os.Getenv("SMTP_SENDER_NAME")

	portStr := os.Getenv("SMTP_PORT")
	if portStr == "" {
		portStr = "587"
	}

	port, err := strconv.Atoi(portStr)

	log.Println("=== SMTP Configuration ===")
	log.Println("SMTP_HOST:", host)
	log.Println("SMTP_EMAIL:", email)
	log.Println("SMTP_AUTH_PASSWORD:", password)
	log.Println("SMTP_PORT:", port)
	log.Println("SMTP_SENDER_NAME:", name)
	log.Println("==========================")

	if err != nil {
		return nil, fmt.Errorf("SMTP_PORT harus angka, sekarang: %s", portStr)
	}

	if host == "" {
		return nil, fmt.Errorf("SMTP_HOST tidak boleh kosong")
	}
	if email == "" {
		return nil, fmt.Errorf("SMTP_EMAIL tidak boleh kosong")
	}
	if password == "" {
		return nil, fmt.Errorf("SMTP_AUTH_PASSWORD tidak boleh kosong")
	}

	if strings.Contains(name, "<") {
		parts := strings.Split(name, "<")
		name = strings.TrimSpace(parts[0])
	}

	return &MailService{
		host:     host,
		port:     port,
		email:    email,
		password: password,
		name:     name,
	}, nil
}

func (s *MailService) SendEmail(to, subject, body string) error {
	if to == "" {
		return fmt.Errorf("recipient email cannot be empty")
	}
	if subject == "" {
		return fmt.Errorf("subject cannot be empty")
	}
	if body == "" {
		return fmt.Errorf("body cannot be empty")
	}

	senderName := s.name
	if senderName == "" {
		senderName = s.email
	}

	msg := fmt.Sprintf("From: %s <%s>\r\n", senderName, s.email) +
		fmt.Sprintf("To: %s\r\n", to) +
		fmt.Sprintf("Subject: %s\r\n", subject) +
		"MIME-version: 1.0;\r\n" +
		"Content-Type: text/html; charset=\"UTF-8\";\r\n\r\n" +
		body

	auth := smtp.PlainAuth("", s.email, s.password, s.host)

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	log.Printf("Connecting to SMTP server: %s", addr)
	log.Printf("Sending email from: %s to: %s", s.email, to)

	err := smtp.SendMail(addr, auth, s.email, []string{to}, []byte(msg))

	if err != nil {
		log.Printf("Failed to send email to %s: %v", to, err)
		return err
	}

	log.Printf("✓ Email sent successfully to %s", to)
	return nil
}

type EmailJob struct {
	To      string
	Subject string
	Body    string
}

func StartEmailWorkerPool(mailService *MailService, numWorkers int) (chan EmailJob, error) {
	if mailService == nil {
		return nil, fmt.Errorf("mailService cannot be nil")
	}

	if numWorkers <= 0 {
		numWorkers = 3
	}

	jobs := make(chan EmailJob, 100)

	for w := 1; w <= numWorkers; w++ {
		go func(id int) {
			log.Printf("✉ Worker %d started", id)

			defer func() {
				if r := recover(); r != nil {
					log.Printf("Worker %d recovered from panic: %v", id, r)
				}
			}()

			for job := range jobs {
				log.Printf("Worker %d processing email to: %s", id, job.To)

				err := mailService.SendEmail(job.To, job.Subject, job.Body)
				if err != nil {
					log.Printf("Worker %d error: %v", id, err)
				}
			}
			log.Printf("Worker %d stopped", id)
		}(w)
	}

	return jobs, nil
}

func (s *MailService) TestConnection() error {
	log.Printf("Testing SMTP connection to %s:%d", s.host, s.port)

	client, err := smtp.Dial(fmt.Sprintf("%s:%d", s.host, s.port))
	if err != nil {
		return fmt.Errorf("failed to connect to SMTP server: %v", err)
	}
	defer client.Close()

	// Test authentication
	auth := smtp.PlainAuth("", s.email, s.password, s.host)
	if err = client.Auth(auth); err != nil {
		return fmt.Errorf("authentication failed: %v", err)
	}

	log.Println("✓ SMTP connection test successful")
	return nil
}

func (s *MailService) SendTestEmail(to string) error {
	subject := "Test Email from NotaryApp"
	body := `
	<!DOCTYPE html>
	<html>
	<head>
		<style>
			body { font-family: Arial, sans-serif; }
			.container { padding: 20px; background-color: #f4f4f4; }
			.content { background-color: white; padding: 20px; border-radius: 5px; }
			.footer { margin-top: 20px; font-size: 12px; color: #666; }
		</style>
	</head>
	<body>
		<div class="container">
			<div class="content">
				<h2>Test Email</h2>
				<p>This is a test email from NotaryApp.</p>
				<p>If you receive this email, your SMTP configuration is working correctly!</p>
				<p>Time: ` + fmt.Sprintf("%v", os.Getenv("HOSTNAME")) + `</p>
			</div>
			<div class="footer">
				<p>NotaryApp - Automatic Email Service</p>
			</div>
		</div>
	</body>
	</html>
	`

	return s.SendEmail(to, subject, body)
}
