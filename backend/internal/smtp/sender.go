package smtp

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"

	"mailflow/internal/models"
)

type Sender struct {
	host     string
	port     int
	username string
	password string
	useTLS   bool
}

func New(host string, port int, username, password string, useTLS bool) *Sender {
	return &Sender{host: host, port: port, username: username, password: password, useTLS: useTLS}
}

func (s *Sender) Send(from string, payload models.SendPayload) error {
	addr := net.JoinHostPort(s.host, fmt.Sprintf("%d", s.port))

	var conn net.Conn
	var err error

	if s.useTLS {
		conn, err = tls.Dial("tcp", addr, &tls.Config{ServerName: s.host})
	} else {
		conn, err = net.Dial("tcp", addr)
	}
	if err != nil {
		return fmt.Errorf("dial %s: %w", addr, err)
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("smtp client: %w", err)
	}
	defer client.Close()

	if !s.useTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: s.host}); err != nil {
				return fmt.Errorf("starttls: %w", err)
			}
		}
	}

	if s.username != "" {
		auth := smtp.PlainAuth("", s.username, s.password, s.host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("auth: %w", err)
		}
	}

	if err := client.Mail(from); err != nil {
		return fmt.Errorf("MAIL FROM: %w", err)
	}

	recipients := append(payload.To, payload.CC...)
	recipients = append(recipients, payload.BCC...)
	for _, r := range recipients {
		if err := client.Rcpt(r.Address); err != nil {
			return fmt.Errorf("RCPT TO %s: %w", r.Address, err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("DATA: %w", err)
	}

	body := buildMIME(from, payload)
	if _, err := fmt.Fprint(w, body); err != nil {
		return err
	}
	return w.Close()
}

func buildMIME(from string, p models.SendPayload) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("From: %s\r\n", from))
	sb.WriteString(fmt.Sprintf("To: %s\r\n", joinAddresses(p.To)))
	if len(p.CC) > 0 {
		sb.WriteString(fmt.Sprintf("Cc: %s\r\n", joinAddresses(p.CC)))
	}
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", p.Subject))
	if p.InReplyTo != "" {
		sb.WriteString(fmt.Sprintf("In-Reply-To: %s\r\n", p.InReplyTo))
		sb.WriteString(fmt.Sprintf("References: %s\r\n", p.InReplyTo))
	}
	sb.WriteString("MIME-Version: 1.0\r\n")
	if p.BodyHTML != "" {
		sb.WriteString("Content-Type: multipart/alternative; boundary=\"boundary42\"\r\n\r\n")
		sb.WriteString("--boundary42\r\n")
		sb.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
		sb.WriteString(p.BodyText + "\r\n")
		sb.WriteString("--boundary42\r\n")
		sb.WriteString("Content-Type: text/html; charset=UTF-8\r\n\r\n")
		sb.WriteString(p.BodyHTML + "\r\n")
		sb.WriteString("--boundary42--\r\n")
	} else {
		sb.WriteString("Content-Type: text/plain; charset=UTF-8\r\n\r\n")
		sb.WriteString(p.BodyText + "\r\n")
	}
	return sb.String()
}

func joinAddresses(addrs []models.Address) string {
	parts := make([]string, len(addrs))
	for i, a := range addrs {
		if a.Name != "" {
			parts[i] = fmt.Sprintf("%s <%s>", a.Name, a.Address)
		} else {
			parts[i] = a.Address
		}
	}
	return strings.Join(parts, ", ")
}
