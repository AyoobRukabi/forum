package database

import (
	"database/sql" // Added this to resolve the 'undefined: sql' error
	"os"
)

// SetupSchema reads our migrations.sql file and executes it against the DB.
func SetupSchema(db *sql.DB, filepath string) error {
	// Read the migrations file from the disk.
	schema, err := os.ReadFile(filepath)
	if err != nil {
		return err
	}

	// Execute the SQL code to build the tables.
	_, err = db.Exec(string(schema))
	return err
}