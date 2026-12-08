package jwtutil

import (
	"testing"
	"time"
)

func TestGenerateAndParse(t *testing.T) {
	secret := "test-secret-123"
	tok, err := Generate(secret, 42, "admin", time.Hour)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	claims, err := Parse(secret, tok)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	if claims.UserID != 42 || claims.Role != "admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
	if _, err := Parse("wrong-secret", tok); err == nil {
		t.Fatal("expected error for wrong secret")
	}
	if _, err := Parse(secret, "tampered."+tok); err == nil {
		t.Fatal("expected error for malformed token")
	}
}

func TestExpiredTokenRejected(t *testing.T) {
	secret := "test-secret-123"
	tok, err := Generate(secret, 7, "user", -time.Minute)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	if _, err := Parse(secret, tok); err == nil {
		t.Fatal("expected error for expired token")
	}
}
