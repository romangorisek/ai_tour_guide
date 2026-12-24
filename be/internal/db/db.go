package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

func Open(path string) (*sql.DB, error) {
	// Every transaction here writes. Taking the write lock at BEGIN makes a
	// second writer wait out busy_timeout, instead of failing when a transaction
	// that started by reading tries to upgrade its lock (SQLITE_BUSY in WAL).
	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate"
	if path != ":memory:" {
		dsn += "&_pragma=journal_mode(WAL)"
	}
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}
	if path == ":memory:" {
		// Each connection to ":memory:" is its own database, so keep one.
		conn.SetMaxOpenConns(1)
	}
	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}
	return conn, nil
}
