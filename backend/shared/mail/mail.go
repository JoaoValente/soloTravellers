// Package mail sends transactional emails over SMTP.
package mail

import (
	"fmt"
	"log"
	"net/smtp"
	"os"
)

// Mailer sends emails through an SMTP relay. If no host is configured it
// logs instead of sending, so services keep working without SMTP set up
// (e.g. local dev without mailhog).
type Mailer struct {
	host     string
	port     string
	username string
	password string
	from     string
}

// NewMailerFromEnv builds a Mailer from SMTP_HOST, SMTP_PORT, SMTP_USERNAME,
// SMTP_PASSWORD and SMTP_FROM.
func NewMailerFromEnv() *Mailer {
	return &Mailer{
		host:     os.Getenv("SMTP_HOST"),
		port:     getEnv("SMTP_PORT", "587"),
		username: os.Getenv("SMTP_USERNAME"),
		password: os.Getenv("SMTP_PASSWORD"),
		from:     getEnv("SMTP_FROM", "no-reply@solotravellers.app"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Send delivers a plain-text email to a single recipient.
func (m *Mailer) Send(to, subject, body string) error {
	if m.host == "" {
		log.Printf("mail: SMTP_HOST not set, skipping email to %s (subject: %q)", to, subject)
		return nil
	}

	addr := fmt.Sprintf("%s:%s", m.host, m.port)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		m.from, to, subject, body)

	var auth smtp.Auth
	if m.username != "" {
		auth = smtp.PlainAuth("", m.username, m.password, m.host)
	}

	return smtp.SendMail(addr, auth, m.from, []string{to}, []byte(msg))
}

// SendWelcomeEmail sends the new-account welcome message.
func (m *Mailer) SendWelcomeEmail(to, firstName string) error {
	subject := "Welcome to SoloTravellers!"
	body := fmt.Sprintf(
		"Hi %s,\n\nWelcome to SoloTravellers! Your account has been created successfully.\n\nYou can now sign in and start planning your next solo adventure.\n\nSafe travels,\nThe SoloTravellers Team",
		firstName,
	)
	return m.Send(to, subject, body)
}
