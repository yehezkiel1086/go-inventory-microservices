package smtp

import (
	"fmt"
	"net/smtp"

	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/notification-service/internal/adapter/config"
)

type SMTPClient struct {
	conf *config.SMTP
}

func New(conf *config.SMTP) *SMTPClient {
	return &SMTPClient{conf: conf}
}

func (s *SMTPClient) SendEmail(to, subject, body string) error {
	addr := fmt.Sprintf("%s:%s", s.conf.Host, s.conf.Port)
	auth := smtp.PlainAuth("", s.conf.User, s.conf.Password, s.conf.Host)

	msg := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n%s",
		s.conf.User, to, subject, body,
	)

	return smtp.SendMail(addr, auth, s.conf.User, []string{to}, []byte(msg))
}
