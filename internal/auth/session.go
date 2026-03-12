package auth

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

// CreateSession generates a new UUIDv4 token and persists it to the database.
func CreateSession(db *sql.DB, userID int64) (string, error) {
	// Generate a unique, unpredictable 128-bit identifier.
	sessionID := uuid.New().String()
	
	// Sessions are set to expire exactly 24 hours from creation.
	expiresAt := time.Now().Add(24 * time.Hour)

	// Persist the session token linked to the user's ID.
	query := `INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`
	_, err := db.Exec(query, sessionID, userID, expiresAt)
	if err != nil {
		return "", err
	}

	return sessionID, nil
}