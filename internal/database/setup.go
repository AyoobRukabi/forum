package database

import (
	"database/sql"
	"os"
)

// SetupSchema reads the migrations file and executes it against the database.
// STUDENT NOTE: We use os.ReadFile to pull the raw SQL and execute
// it as a single multi-statement blob.
func SetupSchema(db *sql.DB, filepath string) error {
	script, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}

	_, err = db.Exec(string(script))
	return err
}
