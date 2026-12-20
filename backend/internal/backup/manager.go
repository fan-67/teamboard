package backup

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"teamboard/internal/store"
)

var (
	// ErrInvalidName indicates an invalid or unsafe backup filename.
	ErrInvalidName = errors.New("无效的备份文件名")
	// ErrNotFound indicates the requested backup file does not exist.
	ErrNotFound = errors.New("备份文件不存在")
	// ErrUnsupported indicates the current database driver does not support built-in SQLite hot backup.
	ErrUnsupported = errors.New("当前数据库驱动不支持内置 SQLite 热备份（PostgreSQL 请使用 pg_dump）")
)

// FileInfo describes a backup artifact stored on disk.
type FileInfo struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"created_at"`
}

// Manager coordinates manual and scheduled SQLite hot backups and retention rotation.
type Manager struct {
	Store         store.Store
	Dir           string
	Enabled       bool
	IntervalHours int
	RetainDays    int
	Logger        *slog.Logger
	mu            sync.Mutex
}

func (m *Manager) logger() *slog.Logger {
	if m.Logger != nil {
		return m.Logger
	}
	return slog.Default()
}

func (m *Manager) dir() string {
	if d := strings.TrimSpace(m.Dir); d != "" {
		return d
	}
	return "backups"
}

// Supported returns true when the underlying store uses the sqlite driver.
func (m *Manager) Supported() bool {
	return m != nil && m.Store != nil && m.Store.Driver() == "sqlite"
}

// RunNow executes a serialized SQLite hot backup and prunes expired backups.
func (m *Manager) RunNow(ctx context.Context) (*FileInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.Supported() {
		return nil, ErrUnsupported
	}

	dir := m.dir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	now := time.Now()
	base := "teamboard-" + now.Format("20060102-150405")
	name := base + ".db"
	dest := filepath.Join(dir, name)
	if _, err := os.Stat(dest); err == nil {
		ms := now.Nanosecond() / 1e6
		name = fmt.Sprintf("%s-%03d.db", base, ms)
		dest = filepath.Join(dir, name)
		for i := 1; ; i++ {
			if _, statErr := os.Stat(dest); errors.Is(statErr, os.ErrNotExist) {
				break
			}
			name = fmt.Sprintf("%s-%03d-%d.db", base, ms, i)
			dest = filepath.Join(dir, name)
		}
	}

	if err := m.Store.Backup(ctx, dest); err != nil {
		return nil, err
	}

	if err := m.pruneLocked(); err != nil {
		m.logger().Warn("backup prune failed", "err", err)
	}

	info, err := os.Stat(dest)
	if err != nil {
		return nil, err
	}
	return &FileInfo{
		Name:      name,
		Size:      info.Size(),
		CreatedAt: info.ModTime().UTC().Format(time.RFC3339),
	}, nil
}

// Prune deletes backup files older than RetainDays.
func (m *Manager) Prune() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.pruneLocked()
}

func (m *Manager) pruneLocked() error {
	retainDays := m.RetainDays
	if retainDays < 1 {
		retainDays = 14
	}
	dir := m.dir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	cutoff := time.Now().AddDate(0, 0, -retainDays)
	var firstErr error
	for _, entry := range entries {
		if !isBackupFilename(entry.Name()) || entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		if info.ModTime().Before(cutoff) {
			if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
				if firstErr == nil {
					firstErr = err
				}
			}
		}
	}
	return firstErr
}

// List returns available backup files sorted newest-first.
func (m *Manager) List() ([]FileInfo, error) {
	dir := m.dir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []FileInfo{}, nil
		}
		return nil, err
	}

	type itemWithTime struct {
		file    FileInfo
		modTime time.Time
	}
	collected := make([]itemWithTime, 0, len(entries))
	for _, entry := range entries {
		if !isBackupFilename(entry.Name()) || entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		collected = append(collected, itemWithTime{
			file: FileInfo{
				Name:      entry.Name(),
				Size:      info.Size(),
				CreatedAt: info.ModTime().UTC().Format(time.RFC3339),
			},
			modTime: info.ModTime(),
		})
	}

	sort.Slice(collected, func(i, j int) bool {
		if !collected[i].modTime.Equal(collected[j].modTime) {
			return collected[i].modTime.After(collected[j].modTime)
		}
		return collected[i].file.Name > collected[j].file.Name
	})

	out := make([]FileInfo, len(collected))
	for i, item := range collected {
		out[i] = item.file
	}
	return out, nil
}

// ResolvePath validates the backup filename against path traversal and verifies it exists as a regular file.
func (m *Manager) ResolvePath(name string) (string, error) {
	if !isBackupFilename(name) {
		return "", ErrInvalidName
	}
	fullPath := filepath.Join(m.dir(), name)
	info, err := os.Stat(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", ErrNotFound
		}
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", ErrInvalidName
	}
	return fullPath, nil
}

// Delete removes the specified backup file after validating its name.
func (m *Manager) Delete(name string) error {
	fullPath, err := m.ResolvePath(name)
	if err != nil {
		return err
	}
	if err := os.Remove(fullPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ErrNotFound
		}
		return err
	}
	return nil
}

// Start launches the background scheduled backup ticker until ctx is cancelled.
func (m *Manager) Start(ctx context.Context) {
	if !m.Enabled || !m.Supported() {
		m.logger().Info("scheduled backup disabled", "enabled", m.Enabled, "supported", m.Supported())
		return
	}
	hours := m.IntervalHours
	if hours < 1 {
		hours = 24
	}
	interval := time.Duration(hours) * time.Hour
	m.logger().Info("scheduled backup started", "dir", m.dir(), "interval_hours", hours, "retain_days", m.RetainDays)

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
				info, err := m.RunNow(runCtx)
				cancel()
				if err != nil {
					m.logger().Error("scheduled backup failed", "err", err)
					continue
				}
				m.logger().Info("scheduled backup completed", "name", info.Name, "size", info.Size)
			}
		}
	}()
}

func isBackupFilename(name string) bool {
	if name == "" || strings.ContainsAny(name, `/\`) || filepath.Base(name) != name {
		return false
	}
	return strings.HasPrefix(name, "teamboard-") && strings.HasSuffix(name, ".db")
}
