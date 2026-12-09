package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

const defaultDevStudentIDHashSalt = "dev-insecure-student-id-salt-change-me"

// BucketSeed represents a single S3-compatible bucket node in S3_POOL_JSON or single-bucket fallback.
type BucketSeed struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Endpoint        string `json:"endpoint"`
	Region          string `json:"region"`
	Bucket          string `json:"bucket"`
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
	ForcePathStyle  bool   `json:"force_path_style"`
	QuotaBytes      int64  `json:"quota_bytes"`
	Enabled         *bool  `json:"enabled,omitempty"`
}

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	AppPort           string
	AppEnv            string
	DatabaseURL       string
	JWTSecret         string
	StudentIDHashSalt string
	CORSAllowOrigins  []string

	AdminEmail    string
	AdminPassword string
	AdminNickname string

	SMTPHost     string
	SMTPPort     int
	SMTPUseTLS   bool
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	SMTPFromName string

	MaxUploadSizeBytes int64
	DownloadURLTTL     time.Duration
	BucketSeeds        []BucketSeed

	CommentAutoHideThreshold int
	ModerationAPIEnabled     bool
	ModerationAPIBaseURL     string
	ModerationAPIKey         string
	ModerationAPIModel       string
	ModerationThinkDisabled  bool

	BetterHRBUSTPublicKey   string
	BetterHRBUSTExpectedAud string

	MCPEnabled bool
}

// Load reads configuration from environment variables with sensible defaults.
func Load() (*Config, error) {
	maxMB := getEnvInt64("MAX_UPLOAD_SIZE_MB", 100)
	if maxMB <= 0 {
		maxMB = 100
	}

	dlTTLSec := getEnvInt64("DOWNLOAD_URL_TTL_SECONDS", 60)
	if dlTTLSec < 15 {
		dlTTLSec = 15
	} else if dlTTLSec > 600 {
		dlTTLSec = 600
	}

	autoHideThreshold := int(getEnvInt64("COMMENT_AUTO_HIDE_THRESHOLD", 3))
	if autoHideThreshold < 0 {
		autoHideThreshold = 0
	}

	modBaseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("MODERATION_API_BASE_URL")), "/")
	modAPIKey := strings.TrimSpace(os.Getenv("MODERATION_API_KEY"))
	modModel := strings.TrimSpace(getEnv("MODERATION_API_MODEL", "gpt-4o-mini"))
	modEnabled := getEnvBool("MODERATION_API_ENABLED", modBaseURL != "" && modAPIKey != "")
	modDisableThink := getEnvBool("MODERATION_API_DISABLE_THINKING", true)

	originsRaw := getEnv("CORS_ALLOW_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173,http://localhost:5174,http://127.0.0.1:5174")
	var origins []string
	for _, item := range strings.Split(originsRaw, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	appEnv := getEnv("APP_ENV", "development")
	studentIDSalt := strings.TrimSpace(os.Getenv("STUDENT_ID_HASH_SALT"))
	if strings.EqualFold(appEnv, "production") {
		if studentIDSalt == "" || studentIDSalt == defaultDevStudentIDHashSalt {
			return nil, errors.New("STUDENT_ID_HASH_SALT must be configured with a non-default secret in production")
		}
	} else if studentIDSalt == "" {
		log.Println("WARNING: STUDENT_ID_HASH_SALT is not set; using insecure development default")
		studentIDSalt = defaultDevStudentIDHashSalt
	}

	cfg := &Config{
		AppPort:                  getEnv("APP_PORT", "8080"),
		AppEnv:                   appEnv,
		DatabaseURL:              getEnv("DATABASE_URL", "postgres://nekohub:nekohub_change_me_in_prod@localhost:25432/nekohub?sslmode=disable"),
		JWTSecret:                getEnv("JWT_SECRET", "dev-insecure-jwt-secret-change-me"),
		StudentIDHashSalt:        studentIDSalt,
		CORSAllowOrigins:         origins,
		AdminEmail:               strings.TrimSpace(getEnv("ADMIN_EMAIL", "admin@hrbust-nekohub.local")),
		AdminPassword:            getEnv("ADMIN_PASSWORD", "AdminChangeMe123!"),
		AdminNickname:            strings.TrimSpace(getEnv("ADMIN_NICKNAME", "NekoHub管理员")),
		SMTPHost:                 strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPPort:                 int(getEnvInt64("SMTP_PORT", 465)),
		SMTPUseTLS:               getEnvBool("SMTP_USE_TLS", true),
		SMTPUsername:             strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		SMTPPassword:             os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:                 strings.TrimSpace(os.Getenv("SMTP_FROM")),
		SMTPFromName:             strings.TrimSpace(getEnv("SMTP_FROM_NAME", "喵喵枢纽 NekoHub")),
		MaxUploadSizeBytes:       maxMB * 1024 * 1024,
		DownloadURLTTL:           time.Duration(dlTTLSec) * time.Second,
		CommentAutoHideThreshold: autoHideThreshold,
		ModerationAPIEnabled:     modEnabled,
		ModerationAPIBaseURL:     modBaseURL,
		ModerationAPIKey:         modAPIKey,
		ModerationAPIModel:       modModel,
		ModerationThinkDisabled:  modDisableThink,
		BetterHRBUSTPublicKey:    strings.TrimSpace(os.Getenv("BETTERHRBUST_SSO_PUBLIC_KEY")),
		BetterHRBUSTExpectedAud:  strings.TrimSpace(getEnv("BETTERHRBUST_SSO_AUDIENCE", "hrbust-nekohub")),
		MCPEnabled:               getEnvBool("MCP_ENABLED", true),
	}

	seeds, err := parseBucketSeeds()
	if err != nil {
		return nil, err
	}
	cfg.BucketSeeds = seeds
	return cfg, nil
}

func parseBucketSeeds() ([]BucketSeed, error) {
	defaultQuota := getEnvInt64("S3_DEFAULT_QUOTA_BYTES", 10200547328) // ~9.5 GiB safe cap for 10GB R2 free tier
	if raw := strings.TrimSpace(os.Getenv("S3_POOL_JSON")); raw != "" {
		var seeds []BucketSeed
		if err := json.Unmarshal([]byte(raw), &seeds); err != nil {
			return nil, fmt.Errorf("invalid S3_POOL_JSON: %w", err)
		}
		for i := range seeds {
			if seeds[i].Region == "" {
				seeds[i].Region = "auto"
			}
			if seeds[i].QuotaBytes <= 0 {
				seeds[i].QuotaBytes = defaultQuota
			}
		}
		return seeds, nil
	}

	endpoint := strings.TrimSpace(os.Getenv("S3_ENDPOINT"))
	bucket := strings.TrimSpace(os.Getenv("S3_BUCKET"))
	accessKey := strings.TrimSpace(os.Getenv("S3_ACCESS_KEY_ID"))
	secretKey := strings.TrimSpace(os.Getenv("S3_SECRET_ACCESS_KEY"))
	if endpoint == "" || bucket == "" || accessKey == "" || secretKey == "" {
		return nil, nil
	}

	enabled := true
	return []BucketSeed{
		{
			ID:              "default",
			Name:            "默认存储桶",
			Endpoint:        endpoint,
			Region:          getEnv("S3_REGION", "auto"),
			Bucket:          bucket,
			AccessKeyID:     accessKey,
			SecretAccessKey: secretKey,
			ForcePathStyle:  getEnvBool("S3_FORCE_PATH_STYLE", false),
			QuotaBytes:      defaultQuota,
			Enabled:         &enabled,
		},
	}, nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return fallback
	}
	return v
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return v
}
