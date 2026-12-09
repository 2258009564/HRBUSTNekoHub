package verification

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"
)

func signTestSSOToken(t *testing.T, priv ed25519.PrivateKey, claims map[string]any) string {
	t.Helper()
	headerBytes, _ := json.Marshal(map[string]string{
		"alg": "EdDSA",
		"typ": "JWT",
	})
	claimsBytes, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal claims: %v", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(headerBytes) + "." + base64.RawURLEncoding.EncodeToString(claimsBytes)
	sig := ed25519.Sign(priv, []byte(signingInput))
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestSSOProviderExtractAndVerify(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	now := time.Unix(1700000000, 0)
	provider := NewSSOProvider(base64.StdEncoding.EncodeToString(pub), "hrbust-nekohub", func() time.Time { return now })
	if !provider.Info().Available {
		t.Fatal("expected SSOProvider to be available when public key is configured")
	}

	validTok := signTestSSOToken(t, priv, map[string]any{
		"iss":        "betterhrbust-desktop",
		"aud":        "hrbust-nekohub",
		"exp":        now.Add(3 * time.Minute).Unix(),
		"jti":        "jti-unique-1",
		"student_id": "2023010001",
	})

	sid, err := provider.ExtractAndVerify(context.Background(), nil, nil, VerifyPayload{SSOToken: validTok})
	if err != nil {
		t.Fatalf("expected valid token to verify, got %v", err)
	}
	if sid != "2023010001" {
		t.Fatalf("expected student ID 2023010001, got %q", sid)
	}

	// Replay same jti must be rejected
	if _, err := provider.ExtractAndVerify(context.Background(), nil, nil, VerifyPayload{SSOToken: validTok}); err != ErrSSOTokenReplayed {
		t.Fatalf("expected ErrSSOTokenReplayed, got %v", err)
	}

	// Expired token
	expiredTok := signTestSSOToken(t, priv, map[string]any{
		"aud":        "hrbust-nekohub",
		"exp":        now.Add(-1 * time.Minute).Unix(),
		"jti":        "jti-expired",
		"student_id": "2023010001",
	})
	if _, err := provider.ExtractAndVerify(context.Background(), nil, nil, VerifyPayload{SSOToken: expiredTok}); err != ErrSSOTokenExpired {
		t.Fatalf("expected ErrSSOTokenExpired, got %v", err)
	}

	// Wrong audience
	wrongAudTok := signTestSSOToken(t, priv, map[string]any{
		"aud":        "other-app",
		"exp":        now.Add(2 * time.Minute).Unix(),
		"jti":        "jti-wrong-aud",
		"student_id": "2023010001",
	})
	if _, err := provider.ExtractAndVerify(context.Background(), nil, nil, VerifyPayload{SSOToken: wrongAudTok}); err != ErrSSOTokenInvalid {
		t.Fatalf("expected ErrSSOTokenInvalid for wrong aud, got %v", err)
	}

	// Tampered signature
	if _, err := provider.ExtractAndVerify(context.Background(), nil, nil, VerifyPayload{SSOToken: validTok + "tamper"}); err != ErrSSOTokenInvalid {
		t.Fatalf("expected ErrSSOTokenInvalid for tampered signature, got %v", err)
	}

	// Quick-login purpose token must NOT be accepted for campus verification binding
	quickTok := signTestSSOToken(t, priv, map[string]any{
		"iss":        "betterhrbust-android",
		"aud":        "hrbust-nekohub",
		"exp":        now.Add(5 * time.Minute).Unix(),
		"jti":        "jti-quick-1",
		"purpose":    PurposeQuickLogin,
		"student_id": "2023010001",
	})
	if _, err := provider.ExtractAndVerify(context.Background(), nil, nil, VerifyPayload{SSOToken: quickTok}); err != ErrSSOTokenInvalid {
		t.Fatalf("expected ErrSSOTokenInvalid when passing quick-login token to campus verify, got %v", err)
	}

	// Valid quick-login assertion verifies once and rejects replay
	sid, err = provider.VerifyClientAssertion(PurposeQuickLogin, quickTok, true)
	if err != nil || sid != "2023010001" {
		t.Fatalf("expected quick-login assertion to succeed, got sid=%q err=%v", sid, err)
	}
	if _, err := provider.VerifyClientAssertion(PurposeQuickLogin, quickTok, true); err != ErrSSOTokenReplayed {
		t.Fatalf("expected ErrSSOTokenReplayed on second quick-login use, got %v", err)
	}
}
