// Command api runs the AI Tour Guide REST API.
//
//	api migrate   back up the database, then apply pending migrations
//	api serve     serve the API; refuses to start while migrations are pending,
//	              unless APP_ENV=dev, where it migrates on startup
//	api           the local dev server: serve with APP_ENV=dev
//
// Environment: ADDR (default :8080), DB_PATH (default data/app.db), APP_ENV.
// Backups go to backups/ next to the database (ADR-0005).
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"aitourguide/internal/db"
	"aitourguide/internal/server"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cmd, dev := "serve", os.Getenv("APP_ENV") == "dev"
	switch len(os.Args) {
	case 1:
		dev = true
	case 2:
		cmd = os.Args[1]
	default:
		cmd = "" // too many arguments
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var err error
	switch cmd {
	case "migrate":
		err = runMigrate(ctx, logger, dbPath())
	case "serve":
		err = runServe(ctx, logger, dbPath(), dev)
	default:
		fmt.Fprintln(os.Stderr, "usage: api [migrate | serve]")
		os.Exit(2)
	}
	if err != nil {
		logger.Error(cmd+" failed", "err", err)
		os.Exit(1)
	}
}

func dbPath() string {
	if p := os.Getenv("DB_PATH"); p != "" {
		return p
	}
	return filepath.Join("data", "app.db")
}

func openDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("create database dir: %w", err)
	}
	return db.Open(path)
}

// runMigrate backs up the database, then applies pending migrations.
func runMigrate(ctx context.Context, logger *slog.Logger, path string) error {
	conn, err := openDB(path)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	pending, err := db.Pending(ctx, conn, db.Migrations)
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		logger.Info("no pending migrations")
		return nil
	}
	backup, err := db.Backup(ctx, conn, filepath.Join(filepath.Dir(path), "backups"), time.Now())
	if err != nil {
		return err
	}
	logger.Info("backed up database", "path", backup)
	return migrateAndLog(ctx, logger, conn)
}

func migrateAndLog(ctx context.Context, logger *slog.Logger, conn *sql.DB) error {
	applied, err := db.Migrate(ctx, conn, db.Migrations)
	for _, name := range applied {
		logger.Info("applied migration", "name", name)
	}
	return err
}

// runServe serves the API until ctx is done. Outside dev it refuses to start
// while migrations are pending; in dev it applies them first.
func runServe(ctx context.Context, logger *slog.Logger, path string, dev bool) error {
	conn, err := openDB(path)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()

	pending, err := db.Pending(ctx, conn, db.Migrations)
	if err != nil {
		return err
	}
	if len(pending) > 0 {
		if !dev {
			return fmt.Errorf("migrations pending (%s): run `api migrate` first", strings.Join(pending, ", "))
		}
		if err := migrateAndLog(ctx, logger, conn); err != nil {
			return err
		}
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           server.NewRouter(logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		logger.Info("server starting", "addr", addr, "db", path, "dev", dev)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
