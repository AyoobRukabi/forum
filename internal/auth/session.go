package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"time"
)

// CreateSession generates a unique, secure token and stores it in the database.
// It uses a 32-byte random string encoded to base64 for high entropy.
func CreateSession(db *sql.DB, userID int64) (string, error) {
	// Generate 32 bytes of cryptographically secure random data
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	
	// Encode to URLEncoding to ensure the token is safe for cookies and URLs
	token := base64.URLEncoding.EncodeToString(b)
	
	// Set session life to 24 hours
	expiresAt := time.Now().Add(24 * time.Hour)

	// DEV NOTE: We insert only into columns defined in migrations.sql (token, user_id, expires_at)
	_, err := db.Exec(`
		INSERT INTO sessions (token, user_id, expires_at) 
		VALUES (?, ?, ?)`, 
		token, userID, expiresAt)
	
	if err != nil {
		return "", err
	}

	return token, nil
}