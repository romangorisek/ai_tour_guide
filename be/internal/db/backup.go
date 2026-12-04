package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// VACUUM INTO, not a file copy, because it gives a consistent snapshot while the
// database stays open and in WAL mode (ADR-0005).
func Backup(ctx context.Context, conn *sql.DB, dir string, at time.Time) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create backup dir: %w", err)
	}
	path := filepath.Join(dir, at.UTC().Format("20060102T150405Z")+".db")
	if _, err := conn.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return "", fmt.Errorf("back up database to %s: %w", path, err)
	}
	return path, nil
}
