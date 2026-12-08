package mailer

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

var ErrNotConfigured = errors.New("smtp not configured")

type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	FromName string
	UseTLS   bool
}

type Mailer struct {
	cfg     Config
	timeout time.Duration
}

func New(cfg Config) *Mailer {
	cfg.Host = strings.TrimSpace(cfg.Host)
	cfg.From = strings.TrimSpace(cfg.From)
	if cfg.Host == "" || cfg.From == "" {
		return nil
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		cfg.Port = 465
	}
	cfg.Username = strings.TrimSpace(cfg.Username)
	cfg.FromName = strings.TrimSpace(cfg.FromName)
	if cfg.FromName == "" {
		cfg.FromName = "HRBUSTNekoHub"
	}
	return &Mailer{cfg: cfg, timeout: 15 * time.Second}
}

func (m *Mailer) Enabled() bool { return m != nil }

func (m *Mailer) SendVerificationCode(ctx context.Context, to, code string) error {
	return m.sendCodeEmail(
		ctx,
		to,
		"【HRBUSTNekoHub】邮箱注册验证码",
		"你正在注册 HRBUSTNekoHub（哈尔滨理工大学资料共享平台）",
		code,
	)
}

func (m *Mailer) SendCampusVerificationCode(ctx context.Context, to, code string) error {
	return m.sendCodeEmail(
		ctx,
		to,
		"【HRBUSTNekoHub】校园身份认证验证码",
		"你正在进行 HRBUSTNekoHub（哈尔滨理工大学资料共享平台）校园身份认证",
		code,
	)
}

func (m *Mailer) sendCodeEmail(ctx context.Context, to, subject, intro, code string) error {
	body := fmt.Sprintf("你好！\n\n%s，验证码为：\n\n    %s\n\n验证码 10 分钟内有效，请勿泄露给他人。\n如非本人操作，请忽略此邮件。\n", intro, code)
	return m.Send(ctx, to, subject, body)
}

func (m *Mailer) Send(ctx context.Context, to, subject, body string) error {
	if m == nil {
		return ErrNotConfigured
	}
	to = strings.TrimSpace(to)
	if to == "" {
		return errors.New("收件邮箱为空")
	}

	deadline := time.Now().Add(m.timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}

	addr := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	conn, err := m.dial(ctx, addr)
	if err != nil {
		return fmt.Errorf("连接 SMTP 服务器失败: %w", err)
	}
	_ = conn.SetDeadline(deadline)
	defer func() { _ = conn.Close() }()

	client, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		return fmt.Errorf("建立 SMTP 会话失败: %w", err)
	}
	defer func() { _ = client.Close() }()

	if !m.cfg.UseTLS {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(m.tlsConfig()); err != nil {
				return fmt.Errorf("STARTTLS 失败: %w", err)
			}
		}
	}

	if m.cfg.Username != "" && m.cfg.Password != "" {
		auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, m.cfg.Host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP 认证失败: %w", err)
		}
	}

	if err := client.Mail(m.cfg.From); err != nil {
		return fmt.Errorf("MAIL FROM 失败: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("RCPT TO 失败: %w", err)
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP DATA 失败: %w", err)
	}
	if _, err := w.Write(m.buildMessage(to, subject, body)); err != nil {
		_ = w.Close()
		return fmt.Errorf("写入邮件正文失败: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("提交邮件失败: %w", err)
	}
	_ = client.Quit()
	return nil
}

func (m *Mailer) dial(ctx context.Context, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: m.timeout}
	if m.cfg.UseTLS {
		tlsDialer := &tls.Dialer{NetDialer: dialer, Config: m.tlsConfig()}
		return tlsDialer.DialContext(ctx, "tcp", addr)
	}
	return dialer.DialContext(ctx, "tcp", addr)
}

func (m *Mailer) tlsConfig() *tls.Config {
	return &tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12}
}

func (m *Mailer) buildMessage(to, subject, body string) []byte {
	var buf bytes.Buffer
	encodedName := mime.BEncoding.Encode("UTF-8", m.cfg.FromName)
	encodedSubj := mime.BEncoding.Encode("UTF-8", subject)
	buf.WriteString(fmt.Sprintf("From: %s <%s>\r\n", encodedName, m.cfg.From))
	buf.WriteString(fmt.Sprintf("To: <%s>\r\n", to))
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", encodedSubj))
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")

	encoded := base64.StdEncoding.EncodeToString([]byte(body))
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		buf.WriteString(encoded[i:end])
		buf.WriteString("\r\n")
	}
	return buf.Bytes()
}
