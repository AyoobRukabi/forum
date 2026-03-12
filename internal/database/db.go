package database

import (
	"database/sql"
	_ "modernc.org/sqlite" // This is the Pure Go SQLite driver! No CGO needed.
)

// InitDB is the function our main program will call to start the database.
// As students, we want to make sure we handle errors early!
func InitDB(dataSourceName string) (*sql.DB, error) {
	// Open the database file. The driver name is "sqlite" for the modernc package.
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, err // If the file can't open, we stop here.
	}

	// Now we set the "Engineering Pragmas". 
	// These are like 'cheat codes' to make SQLite faster and safer.
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",    // Allows multiple users to read while one writes.
		"PRAGMA synchronous = NORMAL;",  // Makes writing to disk safer and faster.
		"PRAGMA foreign_keys = ON;",    // Ensures linked data (like post authors) stays consistent.
		"PRAGMA busy_timeout = 5000;",   // Tells Go to wait 5 seconds if the DB is busy before failing.
	}

	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close() // Don't leave a broken connection open!
			return nil, err
		}
	}

	// Physicist's Rule: SQLite handles only 1 writer at a time.
	// We set MaxOpenConns to 1 to prevent "Database is locked" errors.
	db.SetMaxOpenConns(1)

	return db, nil // Database is ready for action!
}