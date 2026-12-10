package config

import (
	"testing"
)

func TestProductionRejectsWeakJWTSecret(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("STUDENT_ID_HASH_SALT", "prod-strong-random-secret-key")
	t.Setenv("CORS_ALLOW_ORIGINS", "https://hrbustnekohub.example.com")
	t.Setenv("DATABASE_URL", "postgres://nekohub:strong-prod-password@postgres:5432/nekohub?sslmode=disable")
	t.Setenv("JWT_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for short JWT secret")
	}
	t.Setenv("JWT_SECRET", defaultDevJWTSecret)
	if _, err := Load(); err == nil {
		t.Fatal("expected error for default JWT secret")
	}
	t.Setenv("JWT_SECRET", "prod-jwt-secret-with-at-least-32-characters")
	if _, err := Load(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}

func TestProductionRejectsInsecureCORSAndDatabase(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("STUDENT_ID_HASH_SALT", "prod-strong-random-secret-key")
	t.Setenv("JWT_SECRET", "prod-jwt-secret-with-at-least-32-characters")
	t.Setenv("DATABASE_URL", "postgres://nekohub:strong-prod-password@postgres:5432/nekohub?sslmode=disable")
	t.Setenv("CORS_ALLOW_ORIGINS", "*")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for wildcard CORS")
	}
	t.Setenv("CORS_ALLOW_ORIGINS", "http://hrbustnekohub.example.com")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for non-https CORS")
	}
	t.Setenv("CORS_ALLOW_ORIGINS", "https://hrbustnekohub.example.com")
	t.Setenv("DATABASE_URL", "postgres://nekohub:nekohub_change_me_in_prod@postgres:5432/nekohub?sslmode=disable")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for default database password")
	}
}

func TestSecurityAndLimitDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_TTL_HOURS", "")
	t.Setenv("ADMIN_JWT_TTL_HOURS", "")
	t.Setenv("PASSWORD_MIN_LENGTH", "")
	t.Setenv("UPLOAD_DAILY_MAX_FILES", "")
	t.Setenv("TRUSTED_PROXIES", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTTTL.Hours() != 72 {
		t.Fatalf("JWTTTL = %v", cfg.JWTTTL)
	}
	if cfg.AdminJWTTTL.Hours() != 12 {
		t.Fatalf("AdminJWTTTL = %v", cfg.AdminJWTTTL)
	}
	if cfg.PasswordMinLength != 8 {
		t.Fatalf("PasswordMinLength = %d", cfg.PasswordMinLength)
	}
	if cfg.UploadDailyMaxFiles != 20 {
		t.Fatalf("UploadDailyMaxFiles = %d", cfg.UploadDailyMaxFiles)
	}
	if len(cfg.TrustedProxies) == 0 {
		t.Fatalf("TrustedProxies = %v", cfg.TrustedProxies)
	}
	// The defaults must cover the Docker bridge gateway (172.20.0.1 in
	// production) or X-Forwarded-For is ignored and audit rows record the
	// proxy IP.
	for _, want := range []string{"127.0.0.1", "::1", "172.16.0.0/12"} {
		found := false
		for _, got := range cfg.TrustedProxies {
			if got == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("TrustedProxies = %v, missing %q", cfg.TrustedProxies, want)
		}
	}
}
