package ops

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const sqliteHeaderMagic = "SQLite format 3\x00"

type RestoreResult struct {
	SnapshotPath     string `json:"snapshot_path"`
	TargetDBPath     string `json:"target_db_path"`
	PreRestoreBackup string `json:"pre_restore_backup,omitempty"`
	BytesRestored    int64  `json:"bytes_restored"`
}

func copyRegularFile(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, in)
	syncErr := out.Sync()
	closeErr := out.Close()
	if err := errors.Join(copyErr, syncErr, closeErr); err != nil {
		_ = os.Remove(dst)
		return 0, err
	}
	return n, nil
}

func validateSQLiteSnapshot(ctx context.Context, absSnapshot string) error {
	info, err := os.Stat(absSnapshot)
	if err != nil {
		return fmt.Errorf("snapshot stat failed: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("snapshot is not a regular file")
	}
	if info.Size() < 100 {
		return errors.New("snapshot file is too small to be a valid SQLite database")
	}

	f, err := os.Open(absSnapshot)
	if err != nil {
		return err
	}
	var hdr [16]byte
	_, readErr := io.ReadFull(f, hdr[:])
	_ = f.Close()
	if readErr != nil || string(hdr[:]) != sqliteHeaderMagic {
		return errors.New("snapshot does not have a valid SQLite header")
	}

	dsn := fmt.Sprintf("file:%s?_pragma=query_only(1)&_pragma=busy_timeout(2000)", filepath.ToSlash(absSnapshot))
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open snapshot sqlite: %w", err)
	}
	defer db.Close()

	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil {
		return fmt.Errorf("snapshot integrity_check failed: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(integrity), "ok") {
		return fmt.Errorf("snapshot integrity_check returned %q", integrity)
	}

	var tableCount int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='users'").Scan(&tableCount); err != nil {
		return fmt.Errorf("verify snapshot schema: %w", err)
	}
	if tableCount != 1 {
		return errors.New("snapshot missing required 'users' table")
	}
	return nil
}

// RestoreSQLite verifies a SQLite snapshot and atomically replaces targetDBPath
// after creating a .pre-restore backup of any existing target database.
func RestoreSQLite(ctx context.Context, snapshotPath, targetDBPath string) (*RestoreResult, error) {
	if strings.TrimSpace(snapshotPath) == "" {
		return nil, errors.New("snapshot path is required")
	}
	if strings.TrimSpace(targetDBPath) == "" {
		return nil, errors.New("target database path is required")
	}

	absSnap, err := filepath.Abs(snapshotPath)
	if err != nil {
		return nil, err
	}
	absTarget, err := filepath.Abs(targetDBPath)
	if err != nil {
		return nil, err
	}

	if err := validateSQLiteSnapshot(ctx, absSnap); err != nil {
		return nil, err
	}

	targetDir := filepath.Dir(absTarget)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, fmt.Errorf("create target db dir: %w", err)
	}

	var preRestore string
	if info, statErr := os.Stat(absTarget); statErr == nil && info.Mode().IsRegular() {
		bakPath := fmt.Sprintf("%s.pre-restore-%s.db", absTarget, time.Now().Format("20060102-150405"))
		if _, err := copyRegularFile(absTarget, bakPath); err != nil {
			return nil, fmt.Errorf("create pre-restore backup: %w", err)
		}
		preRestore = bakPath
	}

	for _, suffix := range []string{"-wal", "-shm"} {
		sidecar := absTarget + suffix
		if err := os.Remove(sidecar); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("remove stale sidecar %s: %w", sidecar, err)
		}
	}

	tmpFile, err := os.CreateTemp(targetDir, ".teamboard-restore-*")
	if err != nil {
		return nil, fmt.Errorf("create restore temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	_ = tmpFile.Close()

	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	bytesRestored, err := copyRegularFile(absSnap, tmpPath)
	if err != nil {
		return nil, fmt.Errorf("stage snapshot: %w", err)
	}
	if err := os.Rename(tmpPath, absTarget); err != nil {
		return nil, fmt.Errorf("replace target database: %w", err)
	}
	cleanupTmp = false

	return &RestoreResult{
		SnapshotPath:     absSnap,
		TargetDBPath:     absTarget,
		PreRestoreBackup: preRestore,
		BytesRestored:    bytesRestored,
	}, nil
}
