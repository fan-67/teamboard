package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"teamboard/internal/config"
	"teamboard/internal/httpapi"
	"teamboard/internal/ops"
	"teamboard/internal/store"
)

func runUpgradeCLI(ctx context.Context, cfg config.Config, args []string, logger *slog.Logger) error {
	fs := flag.NewFlagSet("upgrade", flag.ContinueOnError)
	checkOnly := fs.Bool("check", false, "check latest release without downloading")
	dryRun := fs.Bool("dry-run", false, "verify release metadata and SHA256SUMS without modifying disk")
	targetVersion := fs.String("version", "", "upgrade to a specific release tag (e.g. v0.4.0)")
	force := fs.Bool("force", false, "apply even if current version >= target version")
	noBackup := fs.Bool("no-backup", false, "skip pre-upgrade SQLite hot backup")
	if err := fs.Parse(args); err != nil {
		return err
	}

	updater := ops.NewUpdater(cfg.UpdateRepo, httpapi.Version, true)
	if *checkOnly {
		info := updater.CheckLatest(ctx, true)
		enc, _ := json.MarshalIndent(info, "", "  ")
		fmt.Println(string(enc))
		if info.Error != "" {
			return errors.New(info.Error)
		}
		return nil
	}

	var preBackupFn func(context.Context) error
	if !*noBackup && !*dryRun && cfg.DBDriver == "sqlite" {
		preBackupFn = func(bCtx context.Context) error {
			if _, statErr := os.Stat(cfg.SQLiteDBPath); errors.Is(statErr, os.ErrNotExist) {
				return nil
			}
			st, err := store.Open(bCtx, store.Config{
				Driver:          cfg.DBDriver,
				SQLitePath:      cfg.SQLiteDBPath,
				SQLiteReadConns: 1,
			})
			if err != nil {
				return err
			}
			defer func() { _ = st.Close() }()

			dir := strings.TrimSpace(cfg.BackupDir)
			if dir == "" {
				dir = "backups"
			}
			dest := filepath.Join(dir, fmt.Sprintf("teamboard-pre-upgrade-%s.db", time.Now().Format("20060102-150405")))
			if err := st.Backup(bCtx, dest); err != nil {
				return err
			}
			logger.Info("pre-upgrade backup completed", "dest", dest)
			return nil
		}
	}

	res, err := updater.DownloadAndApply(ctx, ops.UpgradeOptions{
		TargetVersion: *targetVersion,
		Force:         *force,
		DryRun:        *dryRun,
		PreBackupFn:   preBackupFn,
	})
	if err != nil {
		return err
	}
	if res.Applied {
		logger.Info("upgrade completed", "from", res.CurrentVersion, "to", res.TargetVersion, "asset", res.AssetName)
	}
	enc, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(enc))
	return nil
}

func runRestoreCLI(ctx context.Context, cfg config.Config, args []string, logger *slog.Logger) error {
	if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
		return fmt.Errorf("usage: %s restore <snapshot.db>", os.Args[0])
	}
	if cfg.DBDriver != "sqlite" {
		return fmt.Errorf("restore subcommand only supports sqlite (current driver: %s)", cfg.DBDriver)
	}
	res, err := ops.RestoreSQLite(ctx, args[0], cfg.SQLiteDBPath)
	if err != nil {
		return err
	}
	logger.Info("database restored", "snapshot", res.SnapshotPath, "target", res.TargetDBPath)
	enc, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(enc))
	return nil
}

func runDoctorCLI(ctx context.Context, cfg config.Config, st store.Store, startedAt time.Time) bool {
	diag := ops.CollectDiagnostics(ctx, ops.DiagnosticsInput{
		Version:    httpapi.Version,
		Cfg:        cfg,
		Store:      st,
		SSEClients: 0,
		StartedAt:  startedAt,
	})

	fmt.Printf("TeamBoard Doctor (version=%s, go=%s, platform=%s/%s, env=%s, driver=%s)\n",
		diag.Version, diag.GoVersion, diag.OS, diag.Arch, diag.AppEnv, diag.DBDriver)
	fmt.Printf("Storage: db=%d bytes | uploads=%d files (%d bytes) | backups=%d files (%d bytes)\n",
		diag.DBSizeBytes, diag.UploadsCount, diag.UploadsSizeBytes, diag.BackupsCount, diag.BackupsSizeBytes)

	hasFail := false
	for _, c := range diag.Checks {
		tag := "[OK]"
		switch c.Status {
		case "warn":
			tag = "[WARN]"
		case "fail":
			tag = "[FAIL]"
			hasFail = true
		}
		fmt.Printf("  %-6s %-16s %s\n", tag, c.Key, c.Detail)
	}
	return hasFail
}
