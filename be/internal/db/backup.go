package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Backup copies the database into dir/<timestamp>.db with VACUUM INTO, a
// consistent copy taken while the database stays open (ADR-0005). It returns
// the path of the copy.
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
