package handler

import (
	"strings"
	"testing"

	"hrbust-nekohub/internal/config"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordPolicy(t *testing.T) {
	h := &AuthHandler{cfg: &config.Config{PasswordMinLength: 8}}
	cases := []struct {
		name     string
		email    string
		password string
		confirm  string
		wantOK   bool
	}{
		{"valid", "alice@stu.hrbust.edu.cn", "neko12345", "neko12345", true},
		{"too short", "alice@stu.hrbust.edu.cn", "neko123", "neko123", false},
		{"no digit", "alice@stu.hrbust.edu.cn", "nekoneko", "nekoneko", false},
		{"no letter", "alice@stu.hrbust.edu.cn", "12345678", "12345678", false},
		{"mismatch", "alice@stu.hrbust.edu.cn", "neko12345", "neko12346", false},
		{"email prefix", "neko12345@stu.hrbust.edu.cn", "neko12345", "neko12345", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg := h.validatePasswordPair(tc.email, tc.password, tc.confirm)
			if tc.wantOK && msg != "" {
				t.Fatalf("expected valid, got %q", msg)
			}
			if !tc.wantOK && msg == "" {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestDummyPasswordHashIsUsable(t *testing.T) {
	if len(dummyPasswordHash) == 0 {
		t.Fatal("dummy hash not initialised")
	}
	if _, err := bcrypt.Cost(dummyPasswordHash); err != nil {
		t.Fatalf("dummy hash invalid: %v", err)
	}
	if !strings.HasPrefix(string(dummyPasswordHash), "$2") {
		t.Fatalf("unexpected hash prefix: %q", dummyPasswordHash)
	}
}
