package db

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func openMigratorDB(t *testing.T) (*sql.DB, *migrate.Migrate) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "migrate.db")
	database, err := sql.Open("sqlite", fmt.Sprintf("file:%s?_pragma=foreign_keys(1)", path))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("migration source: %v", err)
	}
	driver, err := sqlite.WithInstance(database, &sqlite.Config{})
	if err != nil {
		t.Fatalf("migration driver: %v", err)
	}
	m, err := migrate.NewWithInstance("iofs", src, "sqlite3", driver)
	if err != nil {
		t.Fatalf("migrate instance: %v", err)
	}
	return database, m
}

func tableHasColumn(t *testing.T, database *sql.DB, table, column string) bool {
	t.Helper()
	rows, err := database.Query(fmt.Sprintf(`PRAGMA table_info(%s)`, table))
	if err != nil {
		t.Fatalf("pragma table_info(%s): %v", table, err)
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			t.Fatalf("scan table_info: %v", err)
		}
		if name == column {
			return true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate table_info: %v", err)
	}
	return false
}

// TestMigration000055_DownDropsWaveformPeaksKey asserts the waveform peaks
// down migration actually removes the columns so a DB at version 55 can be
// rolled back for use by an older build.
func TestMigration000055_DownDropsWaveformPeaksKey(t *testing.T) {
	database, m := openMigratorDB(t)

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("migrate up: %v", err)
	}
	version, dirty, err := m.Version()
	if err != nil {
		t.Fatalf("version after up: %v", err)
	}
	if dirty {
		t.Fatal("schema is dirty after up")
	}
	if version < 55 {
		t.Fatalf("expected schema version >= 55 after up, got %d", version)
	}
	if !tableHasColumn(t, database, "asset_versions", "waveform_peaks_key") {
		t.Fatal("expected asset_versions.waveform_peaks_key after migrating up to 55")
	}
	if !tableHasColumn(t, database, "variants", "waveform_peaks_key") {
		t.Fatal("expected variants.waveform_peaks_key after migrating up to 55")
	}

	if err := m.Migrate(54); err != nil {
		t.Fatalf("migrate down to 54: %v", err)
	}
	version, dirty, err = m.Version()
	if err != nil {
		t.Fatalf("version after down: %v", err)
	}
	if dirty {
		t.Fatal("schema is dirty after down")
	}
	if version != 54 {
		t.Fatalf("expected schema version 54 after down, got %d", version)
	}
	if tableHasColumn(t, database, "asset_versions", "waveform_peaks_key") {
		t.Fatal("expected asset_versions.waveform_peaks_key to be dropped by down migration")
	}
	if tableHasColumn(t, database, "variants", "waveform_peaks_key") {
		t.Fatal("expected variants.waveform_peaks_key to be dropped by down migration")
	}

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("migrate up again: %v", err)
	}
	version, dirty, err = m.Version()
	if err != nil {
		t.Fatalf("version after second up: %v", err)
	}
	if dirty {
		t.Fatal("schema is dirty after second up")
	}
	if version < 55 {
		t.Fatalf("expected schema version >= 55 after second up, got %d", version)
	}
	if !tableHasColumn(t, database, "asset_versions", "waveform_peaks_key") {
		t.Fatal("expected asset_versions.waveform_peaks_key after migrating up again")
	}
	if !tableHasColumn(t, database, "variants", "waveform_peaks_key") {
		t.Fatal("expected variants.waveform_peaks_key after migrating up again")
	}
}
