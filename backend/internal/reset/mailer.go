// Package reset - Authored by Usama (2023331088) - Day 6
package reset

import (
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strings"
)

// Mailer sends the OTP email. Two implementations:
//   - SMTPMailer: real email (e.g. Gmail SMTP with an App Password)
//   - LogMailer:  development only, prints the OTP in the Go server terminal
type Mailer interface {
	Send(to, subject, body string) error
}

type SMTPMailer struct {
	Host, Port, User, Password, From string
}

func (m SMTPMailer) Send(to, subject, body string) error {
	// Refuse header injection: an address containing a new line could add extra headers (e.g. Bcc).
	if strings.ContainsAny(to+subject, "\r\n") {
		return fmt.Errorf("invalid email header")
	}
	from := m.From
	if from == "" {
		from = m.User
	}
	msg := "From: SUST CSE Portal <" + from + ">\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		body
	auth := smtp.PlainAuth("", m.User, m.Password, m.Host)
	// smtp.SendMail upgrades to TLS (STARTTLS) when the server supports it, as Gmail does on port 587.
	return smtp.SendMail(net.JoinHostPort(m.Host, m.Port), auth, from, []string{to}, []byte(msg))
}

type LogMailer struct{}

func (LogMailer) Send(to, subject, body string) error {
	log.Printf("📧 [DEV MAIL] to=%s subject=%q\n%s", to, subject, body)
	return nil
}
