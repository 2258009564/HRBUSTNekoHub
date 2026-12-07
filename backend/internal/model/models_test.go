package model

import "testing"

func TestUserBadgeLabel(t *testing.T) {
	tests := []struct {
		name     string
		verified bool
		banned   bool
		want     string
	}{
		{"verified active", true, false, "已认证"},
		{"verified banned", true, true, "已认证 · 禁言"},
		{"unverified banned", false, true, "已禁言"},
		{"unverified active", false, false, "未认证"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := User{IsVerified: tc.verified, IsBanned: tc.banned}
			if got := u.BadgeLabel(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
