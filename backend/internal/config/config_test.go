package config

import (
	"testing"
	"time"
)

func TestLoadDownloadURLTTL(t *testing.T) {
	t.Setenv("DOWNLOAD_URL_TTL_SECONDS", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.DownloadURLTTL != 60*time.Second {
		t.Fatalf("default DownloadURLTTL = %v, want 60s", cfg.DownloadURLTTL)
	}

	t.Setenv("DOWNLOAD_URL_TTL_SECONDS", "5")
	cfgLow, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfgLow.DownloadURLTTL != 15*time.Second {
		t.Fatalf("clamped low DownloadURLTTL = %v, want 15s", cfgLow.DownloadURLTTL)
	}

	t.Setenv("DOWNLOAD_URL_TTL_SECONDS", "9999")
	cfgHigh, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfgHigh.DownloadURLTTL != 600*time.Second {
		t.Fatalf("clamped high DownloadURLTTL = %v, want 600s", cfgHigh.DownloadURLTTL)
	}
}

func TestLoadS3PoolAndFallback(t *testing.T) {
	t.Run("valid S3_POOL_JSON applies defaults", func(t *testing.T) {
		t.Setenv("S3_POOL_JSON", `[{"id":"r2-1","name":"R2-1","endpoint":"https://example.r2.cloudflarestorage.com","bucket":"b1","access_key_id":"ak","secret_access_key":"sk"}]`)
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		if len(cfg.BucketSeeds) != 1 {
			t.Fatalf("len(BucketSeeds) = %d, want 1", len(cfg.BucketSeeds))
		}
		if cfg.BucketSeeds[0].Region != "auto" {
			t.Fatalf("default Region = %q, want auto", cfg.BucketSeeds[0].Region)
		}
		if cfg.BucketSeeds[0].QuotaBytes != 10200547328 {
			t.Fatalf("default QuotaBytes = %d", cfg.BucketSeeds[0].QuotaBytes)
		}
	})

	t.Run("invalid S3_POOL_JSON returns error", func(t *testing.T) {
		t.Setenv("S3_POOL_JSON", `{not-json`)
		if _, err := Load(); err == nil {
			t.Fatal("expected error for invalid S3_POOL_JSON")
		}
	})

	t.Run("single bucket fallback", func(t *testing.T) {
		t.Setenv("S3_POOL_JSON", "")
		t.Setenv("S3_ENDPOINT", "https://s3.example.com")
		t.Setenv("S3_BUCKET", "nekohub")
		t.Setenv("S3_ACCESS_KEY_ID", "ak")
		t.Setenv("S3_SECRET_ACCESS_KEY", "sk")
		t.Setenv("MAX_UPLOAD_SIZE_MB", "-5")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		if len(cfg.BucketSeeds) != 1 || cfg.BucketSeeds[0].ID != "default" {
			t.Fatalf("unexpected fallback seeds: %+v", cfg.BucketSeeds)
		}
		if cfg.MaxUploadSizeBytes != 100*1024*1024 {
			t.Fatalf("MaxUploadSizeBytes = %d, want 100MB", cfg.MaxUploadSizeBytes)
		}
	})
}

func TestLoadStudentIDHashSalt(t *testing.T) {
	t.Run("development falls back to default salt", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("STUDENT_ID_HASH_SALT", "")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		if cfg.StudentIDHashSalt != defaultDevStudentIDHashSalt {
			t.Fatalf("StudentIDHashSalt = %q, want %q", cfg.StudentIDHashSalt, defaultDevStudentIDHashSalt)
		}
	})

	t.Run("explicit salt is trimmed and preserved", func(t *testing.T) {
		t.Setenv("APP_ENV", "development")
		t.Setenv("STUDENT_ID_HASH_SALT", "  custom-salt-123  ")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		if cfg.StudentIDHashSalt != "custom-salt-123" {
			t.Fatalf("StudentIDHashSalt = %q, want custom-salt-123", cfg.StudentIDHashSalt)
		}
	})

	t.Run("production rejects missing or default salt", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("STUDENT_ID_HASH_SALT", "")
		if _, err := Load(); err == nil {
			t.Fatal("expected error when STUDENT_ID_HASH_SALT is empty in production")
		}

		t.Setenv("STUDENT_ID_HASH_SALT", defaultDevStudentIDHashSalt)
		if _, err := Load(); err == nil {
			t.Fatal("expected error when STUDENT_ID_HASH_SALT uses dev default in production")
		}

		t.Setenv("STUDENT_ID_HASH_SALT", "prod-strong-random-secret-key")
		t.Setenv("JWT_SECRET", "prod-jwt-secret-with-at-least-32-characters")
		t.Setenv("CORS_ALLOW_ORIGINS", "https://hrbustnekohub.example.com")
		t.Setenv("DATABASE_URL", "postgres://nekohub:strong-prod-password@postgres:5432/nekohub?sslmode=disable")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load failed in production with valid salt: %v", err)
		}
		if cfg.StudentIDHashSalt != "prod-strong-random-secret-key" {
			t.Fatalf("StudentIDHashSalt = %q", cfg.StudentIDHashSalt)
		}
	})
}
