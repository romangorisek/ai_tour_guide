package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"time"
)

//go:embed migrations/*.sql
var embedded embed.FS

// Migrations is the app's migration set, embedded from migrations/.
var Migrations fs.FS = mustSub(embedded, "migrations")

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

var migrationName = regexp.MustCompile(`^(\d{4})_[a-z0-9_]+\.sql$`)

type migration struct {
	version int
	name    string // file name without ".sql", such as "0001_init"
	file    string
}

// load lists the migrations in fsys, sorted by version.
func load(fsys fs.FS) ([]migration, error) {
	files, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}
	var ms []migration
	seen := map[int]string{}
	for _, f := range files {
		m := migrationName.FindStringSubmatch(f)
		if m == nil {
			return nil, fmt.Errorf("migration %q: name must be NNNN_<topic>.sql", f)
		}
		version, _ := strconv.Atoi(m[1])
		if other, ok := seen[version]; ok {
			return nil, fmt.Errorf("migrations %q and %q share version %d", other, f, version)
		}
		seen[version] = f
		ms = append(ms, migration{version: version, name: f[:len(f)-len(path.Ext(f))], file: f})
	}
	sort.Slice(ms, func(i, j int) bool { return ms[i].version < ms[j].version })
	return ms, nil
}

// applied returns the versions recorded in schema_migrations. A database
// without that table has no migrations applied.
func applied(ctx context.Context, conn *sql.DB) (map[int]bool, error) {
	var n int
	err := conn.QueryRowContext(ctx,
		`SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = 'schema_migrations'`).Scan(&n)
	if err != nil {
		return nil, fmt.Errorf("find schema_migrations: %w", err)
	}
	done := map[int]bool{}
	if n == 0 {
		return done, nil
	}
	rows, err := conn.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("read schema_migrations: %w", err)
		}
		done[v] = true
	}
	return done, rows.Err()
}

func pending(ctx context.Context, conn *sql.DB, fsys fs.FS) ([]migration, error) {
	all, err := load(fsys)
	if err != nil {
		return nil, err
	}
	done, err := applied(ctx, conn)
	if err != nil {
		return nil, err
	}
	var todo []migration
	for _, m := range all {
		if !done[m.version] {
			todo = append(todo, m)
		}
	}
	return todo, nil
}

// Pending returns the names of the migrations in fsys that have not been
// applied to conn, in the order they would run.
func Pending(ctx context.Context, conn *sql.DB, fsys fs.FS) ([]string, error) {
	todo, err := pending(ctx, conn, fsys)
	if err != nil {
		return nil, err
	}
	names := make([]string, len(todo))
	for i, m := range todo {
		names[i] = m.name
	}
	return names, nil
}

// Migrate applies the pending migrations in fsys in order, each in its own
// transaction, and returns the names of those it applied. It stops at the
// first failure, leaving that migration and the ones after it unapplied.
func Migrate(ctx context.Context, conn *sql.DB, fsys fs.FS) ([]string, error) {
	todo, err := pending(ctx, conn, fsys)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, m := range todo {
		if err := apply(ctx, conn, fsys, m); err != nil {
			return names, err
		}
		names = append(names, m.name)
	}
	return names, nil
}

func apply(ctx context.Context, conn *sql.DB, fsys fs.FS, m migration) error {
	body, err := fs.ReadFile(fsys, m.file)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", m.name, err)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("apply migration %s: %w", m.name, err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, string(body)); err != nil {
		return fmt.Errorf("apply migration %s: %w", m.name, err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
		m.version, m.name, time.Now().UTC().Format(time.RFC3339)); err != nil {
		return fmt.Errorf("record migration %s: %w", m.name, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", m.name, err)
	}
	return nil
}
