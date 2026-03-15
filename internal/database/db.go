package database

import (
	"database/sql"
	// The officially requested SQLite driver
	_ "github.com/mattn/go-sqlite3"
)

// InitDB is the function our main program will call to start the database.
func InitDB(dataSourceName string) (*sql.DB, error) {
	// Open the database file using the standard "sqlite3" driver name
	db, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, err
	}

	// Engineering Pragmas: 'cheat codes' to make SQLite faster and safer.
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",   // Allows multiple users to read while one writes.
		"PRAGMA synchronous = NORMAL;", // Makes writing to disk safer and faster.
		"PRAGMA foreign_keys = ON;",    // Ensures linked data stays consistent.
		"PRAGMA busy_timeout = 5000;",  // Tells Go to wait 5 seconds if the DB is busy.
	}

	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, err
		}
	}

	// Physicist's Rule: SQLite handles only 1 writer at a time.
	db.SetMaxOpenConns(1)

	return db, nil
}
