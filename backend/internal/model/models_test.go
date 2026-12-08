package model

import "testing"

func TestUserBadgeLabel(t *testing.T) {
	tests := []struct {
		name           string
		role           string
		verified       bool
		featuredAuthor bool
		banned         bool
		wantLabel      string
		wantKind       string
	}{
		{"verified active", RoleUser, true, false, false, "已认证", BadgeVerified},
		{"featured author active", RoleUser, true, true, false, "精选作者", BadgeFeaturedAuthor},
		{"featured author banned falls back", RoleUser, true, true, true, "已认证 · 禁言", BadgeVerifiedBanned},
		{"featured author unverified ignored", RoleUser, false, true, false, "未认证", BadgeNone},
		{"admin ignores featured author label", RoleAdmin, true, true, false, "已认证", BadgeVerified},
		{"verified banned", RoleUser, true, false, true, "已认证 · 禁言", BadgeVerifiedBanned},
		{"unverified banned", RoleUser, false, false, true, "已禁言", BadgeBanned},
		{"unverified active", RoleUser, false, false, false, "未认证", BadgeNone},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := User{
				Role:             tc.role,
				IsVerified:       tc.verified,
				IsFeaturedAuthor: tc.featuredAuthor,
				IsBanned:         tc.banned,
			}
			if got := u.BadgeLabel(); got != tc.wantLabel {
				t.Fatalf("BadgeLabel() = %q, want %q", got, tc.wantLabel)
			}
			if got := u.BadgeKind(); got != tc.wantKind {
				t.Fatalf("BadgeKind() = %q, want %q", got, tc.wantKind)
			}
		})
	}
}
