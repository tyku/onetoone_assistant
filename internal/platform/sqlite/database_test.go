package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestMigration(t *testing.T) {
	for _, scenario := range []string{"upgrade", "snapshot error", "migration error"} {
		t.Run(scenario, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "oneonone.sqlite")
			db, err := Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.Exec("INSERT INTO teams (id, name) VALUES ('team', 'Core')"); err != nil {
				t.Fatal(err)
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			db, err = Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			backups := filepath.Join(filepath.Dir(path), "backups")
			if scenario == "snapshot error" {
				if err := os.WriteFile(backups, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			script := "ALTER TABLE teams ADD COLUMN description TEXT;"
			if scenario == "migration error" {
				script += "INSERT INTO missing_table VALUES (1);"
			}
			files := fstest.MapFS{
				"migrations/001_initial.sql":  {Data: []byte("-- already applied")},
				"migrations/002_meetings.sql": {Data: []byte("-- already applied")},
				"migrations/003_update.sql":   {Data: []byte(script)},
			}
			err = migrate(context.Background(), db, path, true, files)
			if (err == nil) != (scenario == "upgrade") {
				t.Fatalf("unexpected migration result: %v", err)
			}

			wantVersion := 2
			if scenario == "upgrade" {
				wantVersion = 3
			}
			checkTeam(t, db, wantVersion)
			if _, err := db.Exec("SELECT description FROM teams"); (err == nil) != (scenario == "upgrade") {
				t.Fatalf("unexpected updated column result: %v", err)
			}
			if scenario == "snapshot error" {
				return
			}
			copies, err := filepath.Glob(filepath.Join(backups, "*.sqlite"))
			if err != nil || len(copies) != 1 {
				t.Fatalf("expected one snapshot, got %v (%v)", copies, err)
			}
			backup, err := sql.Open("sqlite", copies[0])
			if err != nil {
				t.Fatal(err)
			}
			defer backup.Close()
			checkTeam(t, backup, 2)
		})
	}
}

func checkTeam(t *testing.T, db *sql.DB, version int) {
	t.Helper()
	var name string
	if err := db.QueryRow("SELECT name FROM teams WHERE id = 'team'").Scan(&name); err != nil || name != "Core" {
		t.Fatalf("team name = %q, err = %v", name, err)
	}
	var actual int
	if err := db.QueryRow("PRAGMA user_version").Scan(&actual); err != nil || actual != version {
		t.Fatalf("schema version = %d, want %d, err = %v", actual, version, err)
	}
}
