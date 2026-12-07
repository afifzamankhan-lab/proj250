// Package reset - Usama (2023331088), Day 6
package reset

import (
	"fmt"
	"log"
	"net"
	"net/smtp"
	"strings"
)

// Mailer: OTP er email pathay. duita implementation:
// - SMTPMailer: asol email (jemon App Password diye Gmail SMTP)
// - LogMailer:  shudhu development, OTP Go server er terminal e print kore
type Mailer interface {
	Send(to, subject, body string) error
}

type SMTPMailer struct {
	Host, Port, User, Password, From string
}

func (m SMTPMailer) Send(to, subject, body string) error {
	// header injection atkai: address e new line thakle extra header (jemon Bcc) dhukano jay.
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
	// server parle smtp.SendMail TLS (STARTTLS) e chole jay, Gmail port 587 e jeta kore.
	return smtp.SendMail(net.JoinHostPort(m.Host, m.Port), auth, from, []string{to}, []byte(msg))
}

type LogMailer struct{}

func (LogMailer) Send(to, subject, body string) error {
	log.Printf("[DEV MAIL] to=%s subject=%q\n%s", to, subject, body)
	return nil
}
