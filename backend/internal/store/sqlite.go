package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func init() {
	Register("sqlite", openSQLite)
}

func openSQLite(ctx context.Context, cfg Config) (Store, error) {
	dbPath := cfg.SQLitePath
	if dbPath == "" {
		dbPath = filepath.Join("data", "teamboard.db")
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create sqlite dir: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)", filepath.ToSlash(dbPath))

	// Dedicated single-writer connection eliminates SQLITE_BUSY write contention.
	writeDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite write pool: %w", err)
	}
	writeDB.SetMaxOpenConns(1)
	writeDB.SetMaxIdleConns(1)

	if _, err := writeDB.ExecContext(ctx, "PRAGMA journal_mode=WAL;"); err != nil {
		_ = writeDB.Close()
		return nil, fmt.Errorf("enable sqlite WAL: %w", err)
	}

	// Concurrent reader pool leverages WAL snapshots without blocking on reads.
	readConns := cfg.SQLiteReadConns
	if readConns < 1 {
		readConns = 8
	}
	readDB, err := sql.Open("sqlite", dsn+"&_pragma=query_only(1)")
	if err != nil {
		_ = writeDB.Close()
		return nil, fmt.Errorf("open sqlite read pool: %w", err)
	}
	readDB.SetMaxOpenConns(readConns)
	readDB.SetMaxIdleConns(readConns)

	s := &SQLStore{
		driver:  "sqlite",
		readDB:  readDB,
		writeDB: writeDB,
		dialect: sqliteDialect{},
		dbPath:  dbPath,
	}
	if err := s.Migrate(ctx); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}
