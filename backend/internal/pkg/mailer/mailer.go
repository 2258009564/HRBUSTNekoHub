package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"mime"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

//go:embed assets/logo.png
var embeddedLogoPNG []byte

const brandName = "理工猫娘聚集地NekoHub"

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
		cfg.FromName = brandName
	}
	return &Mailer{cfg: cfg, timeout: 15 * time.Second}
}

func (m *Mailer) Enabled() bool { return m != nil }

func (m *Mailer) SendVerificationCode(ctx context.Context, to, code string) error {
	return m.sendCodeEmail(
		ctx,
		to,
		"【"+brandName+"】邮箱注册验证码",
		"账号注册验证",
		"你正在注册 "+brandName+"（哈尔滨理工大学学习资料共享平台）",
		code,
	)
}

func (m *Mailer) SendLoginCode(ctx context.Context, to, code string) error {
	return m.sendCodeEmail(
		ctx,
		to,
		"【"+brandName+"】邮箱登录验证码",
		"邮箱快捷登录",
		"你正在使用邮箱验证码登录 "+brandName+"（哈尔滨理工大学学习资料共享平台）",
		code,
	)
}

func (m *Mailer) SendPasswordResetCode(ctx context.Context, to, code string) error {
	return m.sendCodeEmail(
		ctx,
		to,
		"【"+brandName+"】重置密码验证码",
		"密码重置验证",
		"你正在重置 "+brandName+"（哈尔滨理工大学学习资料共享平台）的登录密码",
		code,
	)
}

func (m *Mailer) SendCampusVerificationCode(ctx context.Context, to, code string) error {
	return m.sendCodeEmail(
		ctx,
		to,
		"【"+brandName+"】校园身份认证验证码",
		"校园身份认证",
		"你正在进行 "+brandName+"（哈尔滨理工大学学习资料共享平台）校园身份认证",
		code,
	)
}

type codeEmailTemplateData struct {
	BrandName string
	Badge     string
	Intro     string
	Code      string
	Year      int
}

var codeEmailHTMLTmpl = template.Must(template.New("code_email").Parse(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>{{.BrandName}}</title>
</head>
<body style="margin:0;padding:0;background-color:#f6f3f8;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','Hiragino Sans GB','Microsoft YaHei',sans-serif;color:#1d1b20;">
  <table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" style="background-color:#f6f3f8;padding:32px 16px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellspacing="0" cellpadding="0" border="0" style="max-width:540px;background-color:#ffffff;border-radius:24px;overflow:hidden;border:1px solid #e7e0ec;box-shadow:0 8px 24px rgba(103,80,164,0.08);">
          <tr>
            <td style="background:linear-gradient(135deg,#6750a4 0%,#9a82db 100%);padding:28px 32px;text-align:center;">
              <img src="cid:nekohub-logo" alt="{{.BrandName}}" width="68" height="68" style="display:block;margin:0 auto 12px;width:68px;height:68px;border-radius:18px;border:2px solid rgba(255,255,255,0.45);background-color:#ffffff;object-fit:cover;" />
              <div style="font-size:20px;font-weight:700;color:#ffffff;letter-spacing:0.3px;">{{.BrandName}}</div>
              <div style="margin-top:4px;font-size:13px;color:rgba(255,255,255,0.88);">哈尔滨理工大学学习资料共享平台</div>
            </td>
          </tr>
          <tr>
            <td style="padding:32px;">
              <div style="display:inline-block;padding:4px 12px;border-radius:999px;background-color:#eaddff;color:#21005d;font-size:12px;font-weight:600;">
                {{.Badge}}
              </div>
              <p style="margin:16px 0 0;font-size:15px;line-height:1.7;color:#49454f;">
                你好！<br />{{.Intro}}，请使用下方 6 位数字验证码完成验证：
              </p>
              <div style="margin:24px 0;padding:20px 16px;border-radius:16px;background-color:#f3edf7;border:1px dashed #b69df8;text-align:center;">
                <div style="font-family:'SFMono-Regular',Consolas,'Liberation Mono',Menlo,monospace;font-size:34px;font-weight:700;letter-spacing:8px;color:#4f378b;line-height:1.2;">
                  {{.Code}}
                </div>
                <div style="margin-top:8px;font-size:12px;color:#625b71;">
                  验证码 10 分钟内有效
                </div>
              </div>
              <p style="margin:0;font-size:13px;line-height:1.6;color:#79747e;">
                为了你的账号安全，请勿将验证码泄露给他人。如非本人操作，请直接忽略此邮件。
              </p>
            </td>
          </tr>
          <tr>
            <td style="padding:18px 32px;background-color:#faf8fc;border-top:1px solid #eee8f4;text-align:center;font-size:12px;color:#79747e;">
              © {{.Year}} {{.BrandName}} · 哈尔滨理工大学
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`))

func (m *Mailer) sendCodeEmail(ctx context.Context, to, subject, badge, intro, code string) error {
	if m == nil {
		return ErrNotConfigured
	}
	plainBody := fmt.Sprintf("你好！\n\n%s，验证码为：\n\n    %s\n\n验证码 10 分钟内有效，请勿泄露给他人。\n如非本人操作，请忽略此邮件。\n\n—— %s", intro, code, brandName)
	var htmlBuf bytes.Buffer
	if err := codeEmailHTMLTmpl.Execute(&htmlBuf, codeEmailTemplateData{
		BrandName: brandName,
		Badge:     badge,
		Intro:     intro,
		Code:      code,
		Year:      time.Now().Year(),
	}); err != nil {
		return fmt.Errorf("渲染邮件模板失败: %w", err)
	}
	return m.sendRaw(ctx, to, m.buildMultipartMessage(to, subject, plainBody, htmlBuf.String(), embeddedLogoPNG))
}

func (m *Mailer) Send(ctx context.Context, to, subject, body string) error {
	if m == nil {
		return ErrNotConfigured
	}
	return m.sendRaw(ctx, to, m.buildMessage(to, subject, body))
}

func (m *Mailer) sendRaw(ctx context.Context, to string, rawMsg []byte) error {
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
	if _, err := w.Write(rawMsg); err != nil {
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

func writeBase64Wrapped(buf *bytes.Buffer, raw []byte) {
	encoded := base64.StdEncoding.EncodeToString(raw)
	for i := 0; i < len(encoded); i += 76 {
		end := i + 76
		if end > len(encoded) {
			end = len(encoded)
		}
		buf.WriteString(encoded[i:end])
		buf.WriteString("\r\n")
	}
}

func randomBoundary(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("nekohub_%s_%s", prefix, hex.EncodeToString(b[:]))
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
	writeBase64Wrapped(&buf, []byte(body))
	return buf.Bytes()
}

func (m *Mailer) buildMultipartMessage(to, subject, plainBody, htmlBody string, logoPNG []byte) []byte {
	relBoundary := randomBoundary("rel")
	altBoundary := randomBoundary("alt")

	var buf bytes.Buffer
	encodedName := mime.BEncoding.Encode("UTF-8", m.cfg.FromName)
	encodedSubj := mime.BEncoding.Encode("UTF-8", subject)
	buf.WriteString(fmt.Sprintf("From: %s <%s>\r\n", encodedName, m.cfg.From))
	buf.WriteString(fmt.Sprintf("To: <%s>\r\n", to))
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", encodedSubj))
	buf.WriteString("MIME-Version: 1.0\r\n")
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/related; boundary=%q\r\n\r\n", relBoundary))

	// multipart/alternative wrapper for text/plain + text/html
	buf.WriteString(fmt.Sprintf("--%s\r\n", relBoundary))
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=%q\r\n\r\n", altBoundary))

	buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
	buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	writeBase64Wrapped(&buf, []byte(plainBody))
	buf.WriteString("\r\n")

	buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
	buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	writeBase64Wrapped(&buf, []byte(htmlBody))
	buf.WriteString("\r\n")

	buf.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))

	if len(logoPNG) > 0 {
		buf.WriteString(fmt.Sprintf("--%s\r\n", relBoundary))
		buf.WriteString("Content-Type: image/png; name=\"nekohub-logo.png\"\r\n")
		buf.WriteString("Content-Transfer-Encoding: base64\r\n")
		buf.WriteString("Content-ID: <nekohub-logo>\r\n")
		buf.WriteString("Content-Disposition: inline; filename=\"nekohub-logo.png\"\r\n\r\n")
		writeBase64Wrapped(&buf, logoPNG)
		buf.WriteString("\r\n")
	}

	buf.WriteString(fmt.Sprintf("--%s--\r\n", relBoundary))
	return buf.Bytes()
}
