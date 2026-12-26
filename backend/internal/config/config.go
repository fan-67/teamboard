package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds runtime settings loaded from environment variables (and optional .env).
type Config struct {
	AppEnv               string
	Host                 string
	Port                 int
	DBDriver             string // "sqlite" (default), "postgres", or any registered driver
	SQLiteDBPath         string
	DatabaseURL          string
	SecretKey            string
	SessionTTLHours      int
	CookieSecure         bool
	DefaultAdminUsername string
	DefaultAdminPassword string
	SQLiteReadConns      int
	PGMaxConns           int
	AllowPrivateWebhooks bool
	BackupEnabled        bool
	BackupDir            string
	BackupIntervalHours  int
	BackupRetainDays     int
	UploadDir            string
	MaxUploadMB          int
	UpdateCheckEnabled   bool
	UpdateRepo           string
}

func (c Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, "production")
}

func (c Config) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// Load reads optional .env file (without overriding existing OS env vars) and populates Config.
func Load() (Config, error) {
	loadDotEnv(".env")

	appEnv := strings.ToLower(envOr("APP_ENV", "development"))
	isProd := appEnv == "production"

	cookieSecure := isProd
	if raw := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid COOKIE_SECURE %q: %w", raw, err)
		}
		cookieSecure = b
	}

	port, err := envInt("PORT", 8000)
	if err != nil {
		return Config{}, err
	}
	ttl, err := envInt("SESSION_TTL_HOURS", 24)
	if err != nil {
		return Config{}, err
	}
	sqliteReadConns, err := envInt("SQLITE_READ_CONNS", 8)
	if err != nil {
		return Config{}, err
	}
	pgMaxConns, err := envInt("PG_MAX_CONNS", 16)
	if err != nil {
		return Config{}, err
	}
	allowPrivateWebhooks := false
	if raw := strings.TrimSpace(os.Getenv("ALLOW_PRIVATE_WEBHOOKS")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid ALLOW_PRIVATE_WEBHOOKS %q: %w", raw, err)
		}
		allowPrivateWebhooks = b
	}
	backupEnabled := true
	if raw := strings.TrimSpace(os.Getenv("BACKUP_ENABLED")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid BACKUP_ENABLED %q: %w", raw, err)
		}
		backupEnabled = b
	}
	backupIntervalHours, err := envInt("BACKUP_INTERVAL_HOURS", 24)
	if err != nil {
		return Config{}, err
	}
	backupRetainDays, err := envInt("BACKUP_RETAIN_DAYS", 14)
	if err != nil {
		return Config{}, err
	}
	maxUploadMB, err := envInt("MAX_UPLOAD_MB", 20)
	if err != nil {
		return Config{}, err
	}
	if maxUploadMB < 1 {
		maxUploadMB = 1
	} else if maxUploadMB > 100 {
		maxUploadMB = 100
	}
	updateCheckEnabled := true
	if raw := strings.TrimSpace(os.Getenv("UPDATE_CHECK_ENABLED")); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid UPDATE_CHECK_ENABLED %q: %w", raw, err)
		}
		updateCheckEnabled = b
	}
	updateRepo := envOr("UPDATE_REPO", "fan-67/teamboard")

	driver := strings.ToLower(strings.TrimSpace(envOr("DB_DRIVER", "")))
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if driver == "" {
		if strings.HasPrefix(dbURL, "postgres://") || strings.HasPrefix(dbURL, "postgresql://") {
			driver = "postgres"
		} else {
			driver = "sqlite"
		}
	}

	cfg := Config{
		AppEnv:               appEnv,
		Host:                 envOr("HOST", "127.0.0.1"),
		Port:                 port,
		DBDriver:             driver,
		SQLiteDBPath:         envOr("SQLITE_DB_PATH", filepath.Join("data", "teamboard.db")),
		DatabaseURL:          dbURL,
		SecretKey:            strings.TrimSpace(os.Getenv("SECRET_KEY")),
		SessionTTLHours:      ttl,
		CookieSecure:         cookieSecure,
		DefaultAdminUsername: envOr("DEFAULT_ADMIN_USERNAME", "admin"),
		DefaultAdminPassword: envOr("DEFAULT_ADMIN_PASSWORD", ""),
		SQLiteReadConns:      sqliteReadConns,
		PGMaxConns:           pgMaxConns,
		AllowPrivateWebhooks: allowPrivateWebhooks,
		BackupEnabled:        backupEnabled,
		BackupDir:            envOr("BACKUP_DIR", "backups"),
		BackupIntervalHours:  backupIntervalHours,
		BackupRetainDays:     backupRetainDays,
		UploadDir:            envOr("UPLOAD_DIR", "./uploads"),
		MaxUploadMB:          maxUploadMB,
		UpdateCheckEnabled:   updateCheckEnabled,
		UpdateRepo:           updateRepo,
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate enforces fail-fast safety rules in production.
func (c Config) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid PORT %d", c.Port)
	}
	if c.SessionTTLHours < 1 {
		return fmt.Errorf("invalid SESSION_TTL_HOURS %d", c.SessionTTLHours)
	}
	if c.BackupIntervalHours < 1 {
		return fmt.Errorf("invalid BACKUP_INTERVAL_HOURS %d", c.BackupIntervalHours)
	}
	if c.BackupRetainDays < 1 {
		return fmt.Errorf("invalid BACKUP_RETAIN_DAYS %d", c.BackupRetainDays)
	}
	if c.DBDriver == "postgres" && c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required when DB_DRIVER=postgres")
	}
	if c.IsProduction() {
		if len(c.SecretKey) < 32 || c.SecretKey == "change-me-in-production" {
			return fmt.Errorf("production requires SECRET_KEY with at least 32 characters")
		}
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", key, raw, err)
	}
	return n, nil
}

func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k != "" {
			if _, exists := os.LookupEnv(k); !exists {
				_ = os.Setenv(k, v)
			}
		}
	}
}
