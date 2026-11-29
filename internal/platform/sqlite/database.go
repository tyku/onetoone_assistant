package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func Open(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("create data directory: %w", err)
	}

	options := url.Values{"_pragma": {"foreign_keys(ON)", "busy_timeout(5000)"}}
	location := url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: options.Encode()}
	if filepath.VolumeName(path) != "" {
		location.Path = "/" + location.Path
	}
	dsn := location.String()

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	var existing int
	err = db.QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&existing)
	if err == nil {
		err = migrate(context.Background(), db, path, existing > 0, migrationFiles)
	}
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	return db, nil
}

func migrate(ctx context.Context, db *sql.DB, path string, hasSchema bool, files fs.FS) error {
	entries, err := fs.Glob(files, "migrations/*.sql")
	if err != nil {
		return err
	}
	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return err
	}
	if current < 0 {
		return fmt.Errorf("invalid database schema version %d", current)
	}
	if current > len(entries) {
		return fmt.Errorf("database schema %d is newer than this application", current)
	}
	if current == len(entries) {
		return nil
	}
	if hasSchema || current > 0 {
		if err := snapshot(ctx, db, path); err != nil {
			return fmt.Errorf("snapshot before migration: %w", err)
		}
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Another instance may have migrated the database after the snapshot.
	var lockedVersion int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&lockedVersion); err != nil {
		return err
	}
	if lockedVersion != current {
		return fmt.Errorf("database schema changed during startup, reopen the application")
	}
	for index := current; index < len(entries); index++ {
		name := entries[index]
		version, _, hasName := strings.Cut(filepath.Base(name), "_")
		if number, err := strconv.Atoi(version); !hasName || err != nil || number != index+1 {
			return fmt.Errorf("unexpected migration sequence at %s", name)
		}
		script, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("apply %s: %w", name, err)
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", len(entries))); err != nil {
		return fmt.Errorf("record schema version: %w", err)
	}
	return tx.Commit()
}

func snapshot(ctx context.Context, db *sql.DB, path string) error {
	backups := filepath.Join(filepath.Dir(path), "backups")
	if err := os.MkdirAll(backups, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(backups, "before-migration-*.sqlite")
	if err != nil {
		return err
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		os.Remove(name)
		return err
	}
	// SQLite accepts a zero-length destination and writes a consistent snapshot.
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", name); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}
