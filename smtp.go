package mail

import (
	"bytes"
	"fmt"
	"net/mail"
	"net/smtp"

	"github.com/antonybholmes/go-sys/log"
)

type SMTPMailServer struct {
	from     *mail.Address
	user     string
	password string
	host     string
	addr     string
	port     uint
}

func NewSMTPMailServer(user string, password string, host string, port uint, from *mail.Address) *SMTPMailServer {
	//host := ""
	//port := uint(587)
	addr := fmt.Sprintf("%s:%d", host, port)

	return &SMTPMailServer{
		user:     user,
		password: password,
		host:     host,
		port:     port,
		addr:     addr,
		from:     from}
}

func (mailer *SMTPMailServer) From() *mail.Address {
	return mailer.from
}

func (mailer *SMTPMailServer) SendEmailRaw(to *mail.Address, body []byte) error {
	// Authentication.
	auth := smtp.PlainAuth("", mailer.user, mailer.password, mailer.host)

	// Sending email.
	if err := smtp.SendMail(mailer.addr, auth, mailer.from.Address,
		[]string{to.Address},
		body); err != nil {
		log.Error().Msgf("%s", err)
		return err
	}

	log.Debug().Msgf("email to %s sent successfully", to.Address)

	return nil
}

func (mailer *SMTPMailServer) SendEmail(to *mail.Address, subject string, message string) error {
	var body bytes.Buffer

	mailer.plainEmailHeader(to, subject, &body)
	emailLine(message, &body)

	return mailer.SendEmailRaw(to, body.Bytes())
}

func (mailer *SMTPMailServer) SendHtmlEmail(to *mail.Address, subject string, message string) error {
	var body bytes.Buffer

	mailer.htmlEmailHeader(to, subject, &body)
	emailLine(message, &body)

	return mailer.SendEmailRaw(to, body.Bytes())
}

func (mailer *SMTPMailServer) htmlEmailHeader(to *mail.Address, subject string, body *bytes.Buffer) {
	emailLine("MIME-version: 1.0", body)
	emailLine("Content-Type: text/html; charset=\"UTF-8\";", body)
	mailer.plainEmailHeader(to, subject, body)
}

func (mailer *SMTPMailServer) plainEmailHeader(to *mail.Address, subject string, body *bytes.Buffer) {
	emailLine(fmt.Sprintf("From: %s", mailer.from), body)
	emailLine(fmt.Sprintf("To: %s", to), body)
	emailLine(fmt.Sprintf("Subject: %s", subject), body)
	// need empty line between header and body
	emailLine("", body)
}

func emailLine(s string, body *bytes.Buffer) {
	body.Write(fmt.Appendf(nil, "%s\r\n", s))
}
