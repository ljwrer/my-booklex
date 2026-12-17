package database

import (
	"database/sql"
	"embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaFS embed.FS

// Open opens the SQLite database at path and ensures the initial schema exists.
// Missing parent directories are created automatically.
func Open(path string) (*sql.DB, error) {
	if path == "" {
		return nil, fmt.Errorf("database path is empty")
	}

	if path != ":memory:" {
		if dir := filepath.Dir(path); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", buildDSN(path))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}

	if err := createTables(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

// createTables executes the embedded schema. All statements are idempotent
// (CREATE TABLE/INDEX IF NOT EXISTS).
func createTables(db *sql.DB) error {
	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("read schema: %w", err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		return fmt.Errorf("create tables: %w", err)
	}

	if err := migrateLegacyKnownWords(db); err != nil {
		return fmt.Errorf("migrate legacy known words: %w", err)
	}

	return nil
}

// migrateLegacyKnownWords moves rows from the old known_words table into
// word_status as status 'known' and drops the old table. It is a no-op when
// known_words does not exist.
func migrateLegacyKnownWords(db *sql.DB) error {
	var count int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'known_words'`,
	).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return nil
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(
		`INSERT OR IGNORE INTO word_status (language, lemma, status, updated_at)
		 SELECT language, lemma, 'known', created_at FROM known_words`,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(`DROP TABLE known_words`); err != nil {
		return err
	}
	return tx.Commit()
}

// buildDSN builds a modernc.org/sqlite DSN with per-connection pragmas:
// foreign keys enabled, WAL journal mode, and a busy timeout.
func buildDSN(path string) string {
	q := url.Values{}
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(5000)")

	if path == ":memory:" {
		return "file::memory:?mode=memory&cache=shared&" + q.Encode()
	}

	u := url.URL{
		Scheme:   "file",
		Path:     filepath.ToSlash(path),
		RawQuery: q.Encode(),
	}
	return u.String()
}
