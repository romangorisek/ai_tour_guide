package main

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"aitourguide/internal/db"
	"aitourguide/internal/mail"
	"aitourguide/internal/server"
	"aitourguide/internal/traveler"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cmd, dev := "serve", os.Getenv("APP_ENV") == "dev"
	switch len(os.Args) {
	case 1:
		// No subcommand is the dev server, so `go run ./cmd/api` works locally as is.
		dev = true
	case 2:
		cmd = os.Args[1]
	default:
		cmd = ""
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

func runServe(ctx context.Context, logger *slog.Logger, path string, dev bool) error {
	// Checked first, so a missing secret fails before anything else starts.
	access, err := traveler.NewAccessTokens([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return fmt.Errorf("JWT_SECRET: %w", err)
	}
	mailer, publicURL, err := mailConfig(logger, dev)
	if err != nil {
		return err
	}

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
		Handler:           server.NewRouter(logger, traveler.NewService(conn, access, mailer, publicURL, time.Now)),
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

// Outside dev, a missing setting stops the server, so it can't run with
// Verification Links that go nowhere or point to the wrong address.
func mailConfig(logger *slog.Logger, dev bool) (mail.Mailer, string, error) {
	publicURL := strings.TrimSuffix(os.Getenv("PUBLIC_URL"), "/")
	smtpURL, from := os.Getenv("SMTP_URL"), os.Getenv("MAIL_FROM")
	if dev {
		publicURL = cmp.Or(publicURL, "http://localhost:8080")
		from = cmp.Or(from, "AI Tour Guide <noreply@localhost>")
	}
	if u, err := url.Parse(publicURL); err != nil || u.Scheme == "" || u.Host == "" {
		return nil, "", fmt.Errorf("PUBLIC_URL %q: want the API's public address, such as https://example.com/api", publicURL)
	}
	if smtpURL == "" {
		if !dev {
			return nil, "", errors.New("SMTP_URL is not set")
		}
		return mail.Log{Logger: logger}, publicURL, nil
	}
	if from == "" {
		return nil, "", errors.New("MAIL_FROM is not set")
	}
	mailer, err := mail.NewSMTP(smtpURL, from)
	if err != nil {
		return nil, "", fmt.Errorf("SMTP_URL: %w", err)
	}
	return mailer, publicURL, nil
}
