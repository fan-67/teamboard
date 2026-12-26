package ops

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"teamboard/internal/config"
	"teamboard/internal/store"
)

type HealthCheck struct {
	Key    string `json:"key"`
	Status string `json:"status"` // "ok" | "warn" | "fail"
	Detail string `json:"detail"`
}

type SystemDiagnostics struct {
	Version          string        `json:"version"`
	GoVersion        string        `json:"go_version"`
	OS               string        `json:"os"`
	Arch             string        `json:"arch"`
	AppEnv           string        `json:"app_env"`
	DBDriver         string        `json:"db_driver"`
	StartedAt        string        `json:"started_at"`
	UptimeSeconds    int64         `json:"uptime_seconds"`
	Goroutines       int           `json:"goroutines"`
	MemAllocBytes    uint64        `json:"mem_alloc_bytes"`
	MemSysBytes      uint64        `json:"mem_sys_bytes"`
	SSEClients       int           `json:"sse_clients"`
	DBSizeBytes      int64         `json:"db_size_bytes"`
	UploadsSizeBytes int64         `json:"uploads_size_bytes"`
	UploadsCount     int           `json:"uploads_count"`
	BackupsSizeBytes int64         `json:"backups_size_bytes"`
	BackupsCount     int           `json:"backups_count"`
	Checks           []HealthCheck `json:"checks"`
}

type DiagnosticsInput struct {
	Version    string
	Cfg        config.Config
	Store      store.Store
	SSEClients int
	StartedAt  time.Time
}

func dirStats(dir string) (totalBytes int64, count int) {
	if strings.TrimSpace(dir) == "" {
		return 0, 0
	}
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, iErr := d.Info(); iErr == nil && info.Mode().IsRegular() {
			totalBytes += info.Size()
			count++
		}
		return nil
	})
	return totalBytes, count
}

func checkDirWritable(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("upload directory path is empty")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".tb-diag-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return nil
}

func CollectDiagnostics(ctx context.Context, in DiagnosticsInput) SystemDiagnostics {
	started := in.StartedAt
	if started.IsZero() {
		started = time.Now()
	}
	uptime := int64(time.Since(started).Seconds())
	if uptime < 0 {
		uptime = 0
	}

	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	driver := in.Cfg.DBDriver
	if in.Store != nil {
		driver = in.Store.Driver()
	}

	var dbSize int64
	if driver == "sqlite" && strings.TrimSpace(in.Cfg.SQLiteDBPath) != "" {
		if info, err := os.Stat(in.Cfg.SQLiteDBPath); err == nil {
			dbSize = info.Size()
		}
	}

	uploadBytes, uploadCount := dirStats(in.Cfg.UploadDir)
	backupBytes, backupCount := dirStats(in.Cfg.BackupDir)

	checks := make([]HealthCheck, 0, 6)

	// 1. db_ping
	if in.Store == nil {
		checks = append(checks, HealthCheck{Key: "db_ping", Status: "fail", Detail: "store is nil"})
	} else if err := in.Store.Ping(ctx); err != nil {
		checks = append(checks, HealthCheck{Key: "db_ping", Status: "fail", Detail: err.Error()})
	} else {
		checks = append(checks, HealthCheck{Key: "db_ping", Status: "ok", Detail: fmt.Sprintf("%s connected", driver)})
	}

	// 2. app_env
	if in.Cfg.IsProduction() {
		checks = append(checks, HealthCheck{Key: "app_env", Status: "ok", Detail: "production"})
	} else {
		envName := strings.TrimSpace(in.Cfg.AppEnv)
		if envName == "" {
			envName = "development"
		}
		checks = append(checks, HealthCheck{Key: "app_env", Status: "warn", Detail: fmt.Sprintf("running in %s mode", envName)})
	}

	// 3. secret_key
	if len(in.Cfg.SecretKey) >= 32 && in.Cfg.SecretKey != "change-me-in-production" {
		checks = append(checks, HealthCheck{Key: "secret_key", Status: "ok", Detail: "configured (>=32 chars)"})
	} else if in.Cfg.IsProduction() {
		checks = append(checks, HealthCheck{Key: "secret_key", Status: "fail", Detail: "production requires SECRET_KEY >= 32 chars"})
	} else {
		checks = append(checks, HealthCheck{Key: "secret_key", Status: "warn", Detail: "SECRET_KEY unset or <32 chars"})
	}

	// 4. cookie_secure
	if in.Cfg.CookieSecure {
		checks = append(checks, HealthCheck{Key: "cookie_secure", Status: "ok", Detail: "enabled"})
	} else if in.Cfg.IsProduction() {
		checks = append(checks, HealthCheck{Key: "cookie_secure", Status: "warn", Detail: "COOKIE_SECURE is false in production"})
	} else {
		checks = append(checks, HealthCheck{Key: "cookie_secure", Status: "ok", Detail: "disabled in non-production"})
	}

	// 5. backup_enabled
	if driver != "sqlite" {
		checks = append(checks, HealthCheck{Key: "backup_enabled", Status: "ok", Detail: fmt.Sprintf("driver=%s (use native pg_dump)", driver)})
	} else if in.Cfg.BackupEnabled {
		checks = append(checks, HealthCheck{Key: "backup_enabled", Status: "ok", Detail: fmt.Sprintf("enabled (dir=%s, retain=%dd)", in.Cfg.BackupDir, in.Cfg.BackupRetainDays)})
	} else {
		checks = append(checks, HealthCheck{Key: "backup_enabled", Status: "warn", Detail: "SQLite automatic backups disabled"})
	}

	// 6. upload_dir
	if err := checkDirWritable(in.Cfg.UploadDir); err != nil {
		checks = append(checks, HealthCheck{Key: "upload_dir", Status: "fail", Detail: err.Error()})
	} else {
		checks = append(checks, HealthCheck{Key: "upload_dir", Status: "ok", Detail: fmt.Sprintf("%s writable (%d files)", in.Cfg.UploadDir, uploadCount)})
	}

	return SystemDiagnostics{
		Version:          in.Version,
		GoVersion:        runtime.Version(),
		OS:               runtime.GOOS,
		Arch:             runtime.GOARCH,
		AppEnv:           in.Cfg.AppEnv,
		DBDriver:         driver,
		StartedAt:        started.UTC().Format(time.RFC3339),
		UptimeSeconds:    uptime,
		Goroutines:       runtime.NumGoroutine(),
		MemAllocBytes:    mem.Alloc,
		MemSysBytes:      mem.Sys,
		SSEClients:       in.SSEClients,
		DBSizeBytes:      dbSize,
		UploadsSizeBytes: uploadBytes,
		UploadsCount:     uploadCount,
		BackupsSizeBytes: backupBytes,
		BackupsCount:     backupCount,
		Checks:           checks,
	}
}
