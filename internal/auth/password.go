package auth

import (
	"golang.org/x/crypto/bcrypt"
)

// HashPassword takes a user's plain-text password and returns a secure Bcrypt hash.
// This ensures that even if our DB is leaked, passwords remain unreadable.
func HashPassword(password string) (string, error) {
	// We use the mandated cost factor of 12 for high computational resistance.
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

// CheckPasswordHash compares a login attempt's password with the stored hash.
// It uses a constant-time comparison to protect against timing attacks.
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}