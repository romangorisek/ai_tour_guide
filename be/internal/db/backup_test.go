package db_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"aitourguide/internal/db"
)

func TestBackupCopiesTheDatabaseIntoATimestampedFile(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	conn, err := db.Open(filepath.Join(dir, "app.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := db.Migrate(ctx, conn, db.Migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	at := time.Date(2026, 12, 4, 15, 4, 5, 0, time.UTC)
	path, err := db.Backup(ctx, conn, filepath.Join(dir, "backups"), at)
	if err != nil {
		t.Fatalf("backup: %v", err)
	}
	if want := filepath.Join(dir, "backups", "20261204T150405Z.db"); path != want {
		t.Fatalf("backup path = %q, want %q", path, want)
	}

	copied, err := db.Open(path)
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	t.Cleanup(func() { _ = copied.Close() })
	pending, err := db.Pending(ctx, copied, db.Migrations)
	if err != nil {
		t.Fatalf("pending in backup: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("backup has pending migrations %v, want the migrated copy", pending)
	}
}
