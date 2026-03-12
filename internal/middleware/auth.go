package middleware

import (
	"context"
	"database/sql"
	"net/http"
	"time"
)

// UserContextKey is used to store user data in the request context safely.
type UserContextKey string
const UserKey UserContextKey = "user"

// UserSession holds the basic identity of the logged-in user.
type UserSession struct {
	ID       int64
	Username string
}

// AuthMiddleware intercepts requests to check for a valid session cookie.
func AuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Step 1: Check for the session cookie.
			cookie, err := r.Cookie("session_token")
			if err != nil {
				// No cookie found? Proceed as a Guest user.
				next.ServeHTTP(w, r)
				return
			}

			// Step 2: Look up the session in the database.
			var user UserSession
			var expiresAt time.Time
			query := `
				SELECT u.id, u.username, s.expires_at 
				FROM sessions s 
				JOIN users u ON s.user_id = u.id 
				WHERE s.id = ?`
			
			err = db.QueryRow(query, cookie.Value).Scan(&user.ID, &user.Username, &expiresAt)
			
			// Step 3: Check if the session is invalid or expired.
			if err != nil || time.Now().After(expiresAt) {
				// If expired, delete the cookie from the user's browser.
				http.SetCookie(w, &http.Cookie{
					Name:   "session_token",
					Value:  "",
					Path:   "/",
					MaxAge: -1,
				})
				next.ServeHTTP(w, r)
				return
			}

			// Step 4: Session is valid! Add user info to the context.
			ctx := context.WithValue(r.Context(), UserKey, user)
			
			// Send the request to the next handler with the new context.
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}