package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultDevStudentIDHashSalt = "dev-insecure-student-id-salt-change-me"
	defaultDevJWTSecret         = "dev-insecure-jwt-secret-change-me"
	defaultAdminPassword        = "AdminChangeMe123!"

	// defaultTrustedProxies covers loopback plus the private ranges Docker
	// bridge networks use. The backend container is published on
	// 127.0.0.1:18086, so the 1Panel/nginx hop always arrives from the bridge
	// gateway (e.g. 172.20.0.1); without these ranges Gin ignores
	// X-Forwarded-For and every audit row records the proxy IP instead of the
	// real client.
	defaultTrustedProxies = "127.0.0.1,::1,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7"

	defaultIPGeoAPIURL = "https://ipwho.is/{ip}?lang=zh-CN"
)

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

	TrustedProxies []string

	IPGeoEnabled  bool
	IPGeoAPIURL   string
	IPGeoTimeout  time.Duration
	IPGeoCacheTTL time.Duration

	RateLimitEnabled       bool
	LoginIPLimitPerMin     int
	LoginEmailMaxFailures  int
	LoginEmailWindow       time.Duration
	SendCodeIPLimitPerHour int
	RegisterIPLimitPerHour int
	ContentPostLimitPer10  int
	UploadPresignPerHour   int
	UploadDailyMaxFiles    int
	UploadDailyMaxBytes    int64
	AdminRateLimitPerMin   int

	PasswordMinLength int
	JWTTTL            time.Duration
	AdminJWTTTL       time.Duration
	MaxJSONBodyBytes  int64

	SecurityHeadersEnabled bool
	HSTSEnabled            bool

	HTTPReadHeaderTimeout time.Duration
	HTTPReadTimeout       time.Duration
	HTTPWriteTimeout      time.Duration
	HTTPIdleTimeout       time.Duration
	ShutdownTimeout       time.Duration

	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	LogLevel  string
	LogFormat string

	AuditLogRetentionDays int

	AppVersion string
	AppCommit  string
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

	trustedProxies := splitCSV(getEnv("TRUSTED_PROXIES", defaultTrustedProxies))
	ipGeoURL := strings.TrimSpace(getEnv("IP_GEO_API_URL", defaultIPGeoAPIURL))
	ipGeoEnabled := getEnvBool("IP_GEO_ENABLED", ipGeoURL != "") && ipGeoURL != ""
	passwordMinLen := int(getEnvInt64("PASSWORD_MIN_LENGTH", 8))
	if passwordMinLen < 8 {
		passwordMinLen = 8
	} else if passwordMinLen > 72 {
		passwordMinLen = 72
	}
	jwtTTLHours := getEnvInt64("JWT_TTL_HOURS", 72)
	if jwtTTLHours < 1 {
		jwtTTLHours = 1
	} else if jwtTTLHours > 24*30 {
		jwtTTLHours = 24 * 30
	}
	adminJWTTLHours := getEnvInt64("ADMIN_JWT_TTL_HOURS", 12)
	if adminJWTTLHours < 1 {
		adminJWTTLHours = 1
	} else if adminJWTTLHours > 168 {
		adminJWTTLHours = 168
	}
	uploadDailyBytes := getEnvInt64("UPLOAD_DAILY_MAX_BYTES", 1<<30)
	if uploadDailyBytes < maxMB*1024*1024 {
		uploadDailyBytes = maxMB * 1024 * 1024
	}
	uploadDailyFiles := int(getEnvInt64("UPLOAD_DAILY_MAX_FILES", 20))
	if uploadDailyFiles < 1 {
		uploadDailyFiles = 1
	}

	cfg := &Config{
		AppPort:                  getEnv("APP_PORT", "8080"),
		AppEnv:                   appEnv,
		DatabaseURL:              getEnv("DATABASE_URL", "postgres://nekohub:nekohub_change_me_in_prod@localhost:25432/nekohub?sslmode=disable"),
		JWTSecret:                getEnv("JWT_SECRET", defaultDevJWTSecret),
		StudentIDHashSalt:        studentIDSalt,
		CORSAllowOrigins:         origins,
		AdminEmail:               strings.TrimSpace(getEnv("ADMIN_EMAIL", "admin@hrbust-nekohub.local")),
		AdminPassword:            getEnv("ADMIN_PASSWORD", "AdminChangeMe123!"),
		AdminNickname:            strings.TrimSpace(getEnv("ADMIN_NICKNAME", "理工猫咖管理员")),
		SMTPHost:                 strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPPort:                 int(getEnvInt64("SMTP_PORT", 465)),
		SMTPUseTLS:               getEnvBool("SMTP_USE_TLS", true),
		SMTPUsername:             strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		SMTPPassword:             os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:                 strings.TrimSpace(os.Getenv("SMTP_FROM")),
		SMTPFromName:             strings.TrimSpace(getEnv("SMTP_FROM_NAME", "理工猫咖")),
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

		TrustedProxies:         trustedProxies,
		IPGeoEnabled:           ipGeoEnabled,
		IPGeoAPIURL:            ipGeoURL,
		IPGeoTimeout:           time.Duration(clampInt(getEnvInt64("IP_GEO_TIMEOUT_MS", 1500), 200, 10000)) * time.Millisecond,
		IPGeoCacheTTL:          time.Duration(clampInt(getEnvInt64("IP_GEO_CACHE_TTL_MINUTES", 1440), 1, 44640)) * time.Minute,
		RateLimitEnabled:       getEnvBool("RATE_LIMIT_ENABLED", true),
		LoginIPLimitPerMin:     clampInt(getEnvInt64("LOGIN_IP_LIMIT_PER_MIN", 120), 1, 10000),
		LoginEmailMaxFailures:  clampInt(getEnvInt64("LOGIN_EMAIL_MAX_FAILURES", 5), 1, 1000),
		LoginEmailWindow:       time.Duration(clampInt(getEnvInt64("LOGIN_EMAIL_WINDOW_MINUTES", 15), 1, 1440)) * time.Minute,
		SendCodeIPLimitPerHour: clampInt(getEnvInt64("SEND_CODE_IP_LIMIT_PER_HOUR", 100), 1, 100000),
		RegisterIPLimitPerHour: clampInt(getEnvInt64("REGISTER_IP_LIMIT_PER_HOUR", 50), 1, 100000),
		ContentPostLimitPer10:  clampInt(getEnvInt64("CONTENT_POST_LIMIT_PER_10MIN", 20), 1, 100000),
		UploadPresignPerHour:   clampInt(getEnvInt64("UPLOAD_PRESIGN_LIMIT_PER_HOUR", 30), 1, 100000),
		UploadDailyMaxFiles:    uploadDailyFiles,
		UploadDailyMaxBytes:    uploadDailyBytes,
		AdminRateLimitPerMin:   clampInt(getEnvInt64("ADMIN_RATE_LIMIT_PER_MIN", 60), 1, 100000),

		PasswordMinLength: passwordMinLen,
		JWTTTL:            time.Duration(jwtTTLHours) * time.Hour,
		AdminJWTTTL:       time.Duration(adminJWTTLHours) * time.Hour,
		MaxJSONBodyBytes:  clampInt64(getEnvInt64("MAX_JSON_BODY_BYTES", 1<<20), 1024, 64<<20),

		SecurityHeadersEnabled: getEnvBool("SECURITY_HEADERS_ENABLED", true),
		HSTSEnabled:            getEnvBool("HSTS_ENABLED", true),

		HTTPReadHeaderTimeout: envDurationSeconds("HTTP_READ_HEADER_TIMEOUT_SECONDS", 10),
		HTTPReadTimeout:       envDurationSeconds("HTTP_READ_TIMEOUT_SECONDS", 60),
		HTTPWriteTimeout:      envDurationSeconds("HTTP_WRITE_TIMEOUT_SECONDS", 60),
		HTTPIdleTimeout:       envDurationSeconds("HTTP_IDLE_TIMEOUT_SECONDS", 120),
		ShutdownTimeout:       envDurationSeconds("SHUTDOWN_TIMEOUT_SECONDS", 20),

		DBMaxOpenConns:    clampInt(getEnvInt64("DB_MAX_OPEN_CONNS", 25), 1, 1000),
		DBMaxIdleConns:    clampInt(getEnvInt64("DB_MAX_IDLE_CONNS", 10), 1, 1000),
		DBConnMaxLifetime: time.Duration(clampInt(getEnvInt64("DB_CONN_MAX_LIFETIME_MINUTES", 30), 1, 1440)) * time.Minute,

		LogLevel:              strings.ToLower(getEnv("LOG_LEVEL", "info")),
		LogFormat:             strings.ToLower(getEnv("LOG_FORMAT", defaultLogFormat(appEnv))),
		AuditLogRetentionDays: clampInt(getEnvInt64("AUDIT_LOG_RETENTION_DAYS", 180), 1, 3650),

		AppVersion: getEnv("APP_VERSION", "dev"),
		AppCommit:  strings.TrimSpace(os.Getenv("APP_COMMIT")),
	}

	if err := validateProductionConfig(cfg); err != nil {
		return nil, err
	}

	seeds, err := parseBucketSeeds()
	if err != nil {
		return nil, err
	}
	cfg.BucketSeeds = seeds
	return cfg, nil
}

func defaultLogFormat(appEnv string) string {
	if strings.EqualFold(appEnv, "production") {
		return "json"
	}
	return "text"
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func clampInt(v int64, min, max int) int {
	n := int(v)
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func clampInt64(v int64, min, max int64) int64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func envDurationSeconds(key string, fallback int64) time.Duration {
	sec := getEnvInt64(key, fallback)
	if sec < 1 {
		sec = 1
	}
	return time.Duration(sec) * time.Second
}

func validateProductionConfig(cfg *Config) error {
	if !strings.EqualFold(cfg.AppEnv, "production") {
		return nil
	}
	if cfg.JWTSecret == defaultDevJWTSecret || len(cfg.JWTSecret) < 32 {
		return errors.New("JWT_SECRET must be a unique random secret of at least 32 characters in production")
	}
	if strings.Contains(cfg.DatabaseURL, "nekohub_change_me_in_prod") {
		return errors.New("DATABASE_URL still uses the default password in production")
	}
	for _, origin := range cfg.CORSAllowOrigins {
		if origin == "*" {
			return errors.New("CORS_ALLOW_ORIGINS must not contain wildcard in production")
		}
		if !strings.HasPrefix(origin, "https://") {
			return fmt.Errorf("CORS_ALLOW_ORIGINS entry %q must use https:// in production", origin)
		}
	}
	if cfg.AdminPassword == defaultAdminPassword || len(cfg.AdminPassword) < 12 {
		log.Println("WARNING: ADMIN_PASSWORD is still the default or shorter than 12 characters; change it before launch")
	}
	if len(cfg.TrustedProxies) == 0 {
		log.Println("WARNING: TRUSTED_PROXIES is empty; all requests will share the reverse proxy IP for rate limiting")
	}
	for _, entry := range cfg.TrustedProxies {
		if _, _, err := net.ParseCIDR(entry); err != nil {
			if net.ParseIP(entry) == nil {
				log.Printf("WARNING: TRUSTED_PROXIES entry %q is neither an IP nor a CIDR and will be ignored", entry)
			}
		}
	}
	return nil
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
