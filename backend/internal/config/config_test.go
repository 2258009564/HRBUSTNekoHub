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
