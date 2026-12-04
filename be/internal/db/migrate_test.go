package db_test

import (
	"context"
	"database/sql"
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"

	"aitourguide/internal/db"
)

func openMemory(t *testing.T) *sql.DB {
	t.Helper()
	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestMigrateAppliesEmbeddedMigrationsFromScratch(t *testing.T) {
	ctx := context.Background()
	conn := openMemory(t)

	applied, err := db.Migrate(ctx, conn, db.Migrations)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if want := []string{"0001_init"}; !slices.Equal(applied, want) {
		t.Fatalf("applied = %v, want %v", applied, want)
	}

	pending, err := db.Pending(ctx, conn, db.Migrations)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending after migrate = %v, want none", pending)
	}
}

// testMigrations is the real baseline plus extra migrations, by file name.
func testMigrations(extra map[string]string) fstest.MapFS {
	baseline, err := fs.ReadFile(db.Migrations, "0001_init.sql")
	if err != nil {
		panic(err)
	}
	fsys := fstest.MapFS{"0001_init.sql": {Data: baseline}}
	for name, body := range extra {
		fsys[name] = &fstest.MapFile{Data: []byte(body)}
	}
	return fsys
}

func TestPendingDetectsMigrationsAddedLater(t *testing.T) {
	ctx := context.Background()
	conn := openMemory(t)

	if _, err := db.Migrate(ctx, conn, testMigrations(nil)); err != nil {
		t.Fatalf("migrate baseline: %v", err)
	}

	later := testMigrations(map[string]string{
		"0003_sights.sql":    "CREATE TABLE sights (id INTEGER PRIMARY KEY);",
		"0002_travelers.sql": "CREATE TABLE travelers (id INTEGER PRIMARY KEY);",
	})
	pending, err := db.Pending(ctx, conn, later)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if want := []string{"0002_travelers", "0003_sights"}; !slices.Equal(pending, want) {
		t.Fatalf("pending = %v, want %v", pending, want)
	}

	applied, err := db.Migrate(ctx, conn, later)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if want := []string{"0002_travelers", "0003_sights"}; !slices.Equal(applied, want) {
		t.Fatalf("applied = %v, want %v", applied, want)
	}
}

func TestMigrateStopsAtAFailingMigrationAndRollsItBack(t *testing.T) {
	ctx := context.Background()
	conn := openMemory(t)

	fsys := testMigrations(map[string]string{
		"0002_travelers.sql": "CREATE TABLE travelers (id INTEGER PRIMARY KEY);",
		"0003_broken.sql":    "CREATE TABLE half_done (id INTEGER); NOT VALID SQL;",
		"0004_sights.sql":    "CREATE TABLE sights (id INTEGER PRIMARY KEY);",
	})
	applied, err := db.Migrate(ctx, conn, fsys)
	if err == nil {
		t.Fatal("migrate succeeded, want an error from 0003_broken")
	}
	if want := []string{"0001_init", "0002_travelers"}; !slices.Equal(applied, want) {
		t.Fatalf("applied = %v, want %v", applied, want)
	}

	pending, err := db.Pending(ctx, conn, fsys)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if want := []string{"0003_broken", "0004_sights"}; !slices.Equal(pending, want) {
		t.Fatalf("pending = %v, want %v", pending, want)
	}

	// The broken migration's first statement was rolled back with it, so
	// once the file is fixed, migrating again succeeds.
	fsys["0003_broken.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE half_done (id INTEGER);")}
	if _, err := db.Migrate(ctx, conn, fsys); err != nil {
		t.Fatalf("migrate after fix: %v", err)
	}
}

func TestMigrateRejectsBadlyNamedFiles(t *testing.T) {
	conn := openMemory(t)
	fsys := testMigrations(map[string]string{"2_travelers.sql": "SELECT 1;"})
	if _, err := db.Migrate(context.Background(), conn, fsys); err == nil {
		t.Fatal("migrate succeeded, want an error for 2_travelers.sql")
	}
}
