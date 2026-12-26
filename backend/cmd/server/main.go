package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/automation"
	"teamboard/internal/backup"
	"teamboard/internal/config"
	"teamboard/internal/events"
	"teamboard/internal/httpapi"
	"teamboard/internal/notify"
	"teamboard/internal/ops"
	"teamboard/internal/store"
)

func printUsage() {
	fmt.Fprintf(os.Stderr, "usage: %s [serve|init|backup <dest>|restore <snapshot.db>|upgrade|doctor|seed-demo|version]\n", os.Args[0])
}

func main() {
	startedAt := time.Now()
	logBuf := ops.NewLogBuffer(200)
	logger := slog.New(ops.NewTeeHandler(
		slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		logBuf,
	))
	slog.SetDefault(logger)

	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	if cmd == "version" {
		fmt.Printf("teamboard %s (drivers: %v)\n", httpapi.Version, store.RegisteredDrivers())
		return
	}

	switch cmd {
	case "serve", "init", "backup", "restore", "upgrade", "doctor", "seed-demo":
	default:
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config error", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()

	switch cmd {
	case "restore":
		if err := runRestoreCLI(ctx, cfg, os.Args[2:], logger); err != nil {
			logger.Error("restore failed", "err", err)
			fmt.Fprintf(os.Stderr, "restore failed: %v\n", err)
			os.Exit(1)
		}
		return
	case "upgrade":
		if err := runUpgradeCLI(ctx, cfg, os.Args[2:], logger); err != nil {
			logger.Error("upgrade failed", "err", err)
			fmt.Fprintf(os.Stderr, "upgrade failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	st, err := store.Open(ctx, store.Config{
		Driver:          cfg.DBDriver,
		SQLitePath:      cfg.SQLiteDBPath,
		DatabaseURL:     cfg.DatabaseURL,
		SQLiteReadConns: cfg.SQLiteReadConns,
		PGMaxConns:      cfg.PGMaxConns,
	})
	if err != nil {
		logger.Error("database init failed", "driver", cfg.DBDriver, "err", err)
		os.Exit(1)
	}
	defer func() { _ = st.Close() }()

	if cmd == "doctor" {
		if hasFail := runDoctorCLI(ctx, cfg, st, startedAt); hasFail {
			os.Exit(1)
		}
		return
	}

	if err := seedDefaultAdmin(ctx, st, cfg, logger); err != nil {
		logger.Error("seed admin failed", "err", err)
		os.Exit(1)
	}

	switch cmd {
	case "init":
		logger.Info("database initialized successfully", "driver", st.Driver())
		return
	case "backup":
		dest := fmt.Sprintf("backups/teamboard-%s.db", time.Now().Format("20060102-150405"))
		if len(os.Args) > 2 {
			dest = os.Args[2]
		}
		if err := st.Backup(ctx, dest); err != nil {
			logger.Error("backup failed", "err", err)
			os.Exit(1)
		}
		logger.Info("backup completed", "dest", dest)
		return
	case "seed-demo":
		if err := seedDemoData(ctx, st, logger); err != nil {
			logger.Error("seed-demo failed", "err", err)
			os.Exit(1)
		}
		return
	case "serve":
	}

	bus := events.NewBus(logger)
	sseBroker := events.NewSSEBroker()
	dispatcher := notify.NewDispatcher(logger)
	webhookNotifier := notify.NewWebhookNotifier(st, cfg.AllowPrivateWebhooks, nil)
	channelNotifier := notify.NewChannelNotifier(st, cfg.AllowPrivateWebhooks, nil)
	dispatcher.Register(notify.NewInAppNotifier(st))
	dispatcher.Register(webhookNotifier)
	dispatcher.Register(channelNotifier)
	autoEngine := automation.NewEngine(st, bus, webhookNotifier, logger)
	bus.Subscribe("sse", sseBroker.HandleEvent)
	bus.Subscribe("notify", dispatcher.HandleEvent)
	bus.Subscribe("automation", autoEngine.HandleEvent)

	backupMgr := &backup.Manager{
		Store:         st,
		Dir:           cfg.BackupDir,
		Enabled:       cfg.BackupEnabled,
		IntervalHours: cfg.BackupIntervalHours,
		RetainDays:    cfg.BackupRetainDays,
		Logger:        logger,
	}
	backupCtx, cancelBackup := context.WithCancel(context.Background())
	defer cancelBackup()
	backupMgr.Start(backupCtx)

	srv := &httpapi.Server{
		Cfg:   cfg,
		Store: st,
		Auth: &auth.Manager{
			Store:        st,
			SessionTTL:   time.Duration(cfg.SessionTTLHours) * time.Hour,
			CookieSecure: cfg.CookieSecure,
		},
		Limiter:    auth.NewRateLimiter(5, 5*time.Minute),
		Bus:        bus,
		SSE:        sseBroker,
		Notify:     dispatcher,
		Webhook:    webhookNotifier,
		Channels:   channelNotifier,
		Automation: autoEngine,
		Backup:     backupMgr,
		Updater:    ops.NewUpdater(cfg.UpdateRepo, httpapi.Version, cfg.UpdateCheckEnabled),
		LogBuf:     logBuf,
		StartedAt:  startedAt,
	}

	httpServer := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           httpapi.NewRouter(srv),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("teamboard server listening", "addr", cfg.Addr(), "env", cfg.AppEnv, "driver", st.Driver())
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		cancelBackup()
		logger.Error("server error", "err", err)
		os.Exit(1)
	case sig := <-sigCh:
		logger.Info("shutting down", "signal", sig.String())
		cancelBackup()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
		bus.Wait()
	}
}

func seedDefaultAdmin(ctx context.Context, st store.Store, cfg config.Config, logger *slog.Logger) error {
	count, err := st.CountUsers(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	if strings.TrimSpace(cfg.DefaultAdminPassword) == "" {
		logger.Info("no users found; open the web UI to complete first-run admin setup (/setup)")
		return nil
	}
	hash, err := auth.HashPassword(cfg.DefaultAdminPassword)
	if err != nil {
		return err
	}
	_, err = st.CreateUser(ctx, &store.User{
		Username:           cfg.DefaultAdminUsername,
		Name:               "系统管理员",
		Role:               "管理员",
		TeamRole:           "系统管理员",
		JoinedAt:           time.Now().Format("2006-01-02"),
		Initials:           "管理",
		IsAdmin:            true,
		Permissions:        []string{"team:manage", "task:manage", "flow:manage", "admin:access"},
		PasswordHash:       hash,
		MustChangePassword: false,
		IsActive:           true,
	})
	if err != nil && !errors.Is(err, store.ErrConflict) {
		return err
	}
	logger.Info("seeded default admin account", "username", cfg.DefaultAdminUsername)
	return nil
}
