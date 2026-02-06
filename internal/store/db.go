package store

import (
	"database/sql"

	_ "modernc.org/sqlite"
)

func Open(path string) (*sql.DB, error) {
	dsn := path + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	statements := []string{
		`CREATE TABLE IF NOT EXISTS songs (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			file_path  TEXT NOT NULL UNIQUE,
			file_name  TEXT NOT NULL,
			title      TEXT,
			artist     TEXT,
			album      TEXT,
			genre      TEXT,
			year       INTEGER,
			duration   REAL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS lyrics (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			song_id     INTEGER NOT NULL UNIQUE REFERENCES songs(id) ON DELETE CASCADE,
			content     TEXT NOT NULL,
			source      TEXT,
			status      TEXT NOT NULL DEFAULT 'pending',
			fetched_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			reviewed_at DATETIME
		)`,
		`CREATE TABLE IF NOT EXISTS tags (
			id       INTEGER PRIMARY KEY AUTOINCREMENT,
			name     TEXT NOT NULL UNIQUE,
			category TEXT NOT NULL DEFAULT 'custom'
		)`,
		`CREATE TABLE IF NOT EXISTS song_tags (
			song_id INTEGER NOT NULL REFERENCES songs(id) ON DELETE CASCADE,
			tag_id  INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
			source  TEXT NOT NULL DEFAULT 'auto',
			PRIMARY KEY (song_id, tag_id)
		)`,
	}

	for _, s := range statements {
		if _, err := tx.Exec(s); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	// Migrations that may fail if already applied
	alterStatements := []string{
		`ALTER TABLE lyrics ADD COLUMN synced_content TEXT DEFAULT ''`,
		`ALTER TABLE lyrics ADD COLUMN source_duration REAL DEFAULT 0`,
	}
	for _, s := range alterStatements {
		db.Exec(s) // ignore errors (column may already exist)
	}

	// Additional tables
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS settings (
		key   TEXT PRIMARY KEY,
		value TEXT NOT NULL
	)`)
	return err
}
