package notify

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"cronicle-go/internal/config"
)

// SendEmail 使用现代 SMTP（支持 Plain / STARTTLS / TLS）发送通知邮件
func SendEmail(smtpCfg config.SMTPConfig, toList string, subject, body string) error {
	if !smtpCfg.Enabled || strings.TrimSpace(smtpCfg.Hostname) == "" {
		return nil
	}
	recipients := splitRecipients(toList)
	if len(recipients) == 0 {
		return nil
	}
	port := smtpCfg.Port
	if port <= 0 {
		port = 25
	}
	addr := net.JoinHostPort(smtpCfg.Hostname, fmt.Sprintf("%d", port))
	from := strings.TrimSpace(smtpCfg.From)
	if from == "" {
		from = "cronicle@localhost"
	}

	msg := buildMIME(from, recipients, subject, body)
	tlsCfg := &tls.Config{
		ServerName:         smtpCfg.Hostname,
		InsecureSkipVerify: smtpCfg.SkipCertVerify,
	}

	var auth smtp.Auth
	if smtpCfg.Username != "" {
		auth = smtp.PlainAuth("", smtpCfg.Username, smtpCfg.Password, smtpCfg.Hostname)
	}

	mode := strings.ToLower(strings.TrimSpace(smtpCfg.TLSMode))
	if mode == "tls" || port == 465 {
		conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 15 * time.Second}, "tcp", addr, tlsCfg)
		if err != nil {
			return err
		}
		defer conn.Close()
		c, err := smtp.NewClient(conn, smtpCfg.Hostname)
		if err != nil {
			return err
		}
		defer c.Quit()
		return sendViaClient(c, auth, from, recipients, msg)
	}

	conn, err := net.DialTimeout("tcp", addr, 15*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	c, err := smtp.NewClient(conn, smtpCfg.Hostname)
	if err != nil {
		return err
	}
	defer c.Quit()

	if mode != "none" {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsCfg); err != nil {
				return err
			}
		}
	}
	return sendViaClient(c, auth, from, recipients, msg)
}

func sendViaClient(c *smtp.Client, auth smtp.Auth, from string, recipients []string, msg []byte) error {
	if auth != nil {
		if ok, _ := c.Extension("AUTH"); ok {
			if err := c.Auth(auth); err != nil {
				return err
			}
		}
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, rcpt := range recipients {
		if err := c.Rcpt(rcpt); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		_ = w.Close()
		return err
	}
	return w.Close()
}

func splitRecipients(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		addr := strings.TrimSpace(part)
		if addr != "" {
			out = append(out, addr)
		}
	}
	return out
}

func buildMIME(from string, to []string, subject, body string) []byte {
	headers := []string{
		fmt.Sprintf("From: %s", from),
		fmt.Sprintf("To: %s", strings.Join(to, ", ")),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"",
	}
	return []byte(strings.Join(headers, "\r\n") + body)
}
