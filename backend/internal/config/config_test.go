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
