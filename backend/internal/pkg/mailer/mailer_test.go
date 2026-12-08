package mailer

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestNewMailerDefaultsAndNil(t *testing.T) {
	if m := New(Config{}); m != nil || m.Enabled() {
		t.Fatal("expected nil mailer when host and from are empty")
	}
	if m := New(Config{Host: "smtp.qq.com"}); m != nil {
		t.Fatal("expected nil mailer when from is empty")
	}

	m := New(Config{
		Host: "  smtp.qq.com ",
		Port: 0,
		From: " noreply@example.com ",
	})
	if m == nil || !m.Enabled() {
		t.Fatal("expected enabled mailer")
	}
	if m.cfg.Port != 465 {
		t.Fatalf("default Port = %d, want 465", m.cfg.Port)
	}
	if m.cfg.FromName != brandName {
		t.Fatalf("default FromName = %q, want %q", m.cfg.FromName, brandName)
	}
}

func TestSendNilMailerReturnsErrNotConfigured(t *testing.T) {
	var m *Mailer
	err := m.Send(context.Background(), "stu@hrbust.edu.cn", "test", "body")
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("got err=%v, want ErrNotConfigured", err)
	}
}

func TestBuildMessageEncodesUTF8Base64(t *testing.T) {
	m := New(Config{
		Host:     "smtp.qq.com",
		Port:     465,
		From:     "noreply@example.com",
		FromName: "理工猫娘聚集地",
	})
	body := "你好！验证码为 123456，10 分钟内有效。"
	raw := string(m.buildMessage("stu@hrbust.edu.cn", "【HRBUSTNekoHub】邮箱注册验证码", body))

	if !strings.Contains(raw, "To: <stu@hrbust.edu.cn>\r\n") {
		t.Fatalf("missing To header in:\n%s", raw)
	}
	if !strings.Contains(raw, "Content-Transfer-Encoding: base64\r\n\r\n") {
		t.Fatalf("missing base64 header in:\n%s", raw)
	}

	parts := strings.SplitN(raw, "\r\n\r\n", 2)
	if len(parts) != 2 {
		t.Fatalf("unexpected message format")
	}
	b64 := strings.ReplaceAll(parts[1], "\r\n", "")
	decoded, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatalf("decode base64 body failed: %v", err)
	}
	if string(decoded) != body {
		t.Fatalf("decoded body = %q, want %q", string(decoded), body)
	}
}

func TestSendCampusVerificationCodeNilMailer(t *testing.T) {
	var m *Mailer
	err := m.SendCampusVerificationCode(context.Background(), "2023010101@stu.hrbust.edu.cn", "654321")
	if !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("got err=%v, want ErrNotConfigured", err)
	}
}

func TestSendLoginAndResetCodeNilMailer(t *testing.T) {
	var m *Mailer
	if err := m.SendLoginCode(context.Background(), "stu@hrbust.edu.cn", "123456"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("SendLoginCode got err=%v, want ErrNotConfigured", err)
	}
	if err := m.SendPasswordResetCode(context.Background(), "stu@hrbust.edu.cn", "123456"); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("SendPasswordResetCode got err=%v, want ErrNotConfigured", err)
	}
}

func TestBuildMultipartMessageIncludesHTMLAndInlineLogo(t *testing.T) {
	if len(embeddedLogoPNG) == 0 {
		t.Fatal("expected embeddedLogoPNG to be non-empty")
	}
	m := New(Config{
		Host: "smtp.qq.com",
		Port: 465,
		From: "noreply@example.com",
	})
	var htmlBuf bytes.Buffer
	err := codeEmailHTMLTmpl.Execute(&htmlBuf, codeEmailTemplateData{
		BrandName: brandName,
		Badge:     "邮箱快捷登录",
		Intro:     "你正在使用邮箱验证码登录 " + brandName,
		Code:      "884210",
		Year:      2026,
	})
	if err != nil {
		t.Fatalf("render html template failed: %v", err)
	}
	html := htmlBuf.String()
	if !strings.Contains(html, brandName) || !strings.Contains(html, "884210") || !strings.Contains(html, "cid:nekohub-logo") {
		t.Fatalf("rendered html missing expected brand, code, or cid logo")
	}

	raw := string(m.buildMultipartMessage("stu@hrbust.edu.cn", "【"+brandName+"】邮箱登录验证码", "验证码：884210", html, embeddedLogoPNG))
	for _, want := range []string{
		"Content-Type: multipart/related;",
		"Content-Type: multipart/alternative;",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Type: text/html; charset=UTF-8",
		"Content-Type: image/png; name=\"nekohub-logo.png\"",
		"Content-ID: <nekohub-logo>",
	} {
		if !strings.Contains(raw, want) {
			t.Fatalf("multipart message missing %q", want)
		}
	}
}
