package auth

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// CreateSession generates a unique UUID token and stores it in the database.
func CreateSession(db *sql.DB, userID int64) (string, error) {
	// Generate a standard UUIDv4 for session management
	token := uuid.New().String()

	// Set session life to 24 hours
	expiresAt := time.Now().Add(24 * time.Hour)

	// Insert into the sessions table
	_, err := db.Exec(`
		INSERT INTO sessions (token, user_id, expires_at) 
		VALUES (?, ?, ?)`,
		token, userID, expiresAt)

	if err != nil {
		return "", err
	}

	return token, nil
}
