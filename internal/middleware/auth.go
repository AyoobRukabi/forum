package middleware

import (
	"context"
	"database/sql"
	"net/http"
)

type contextKey string

// UserKey is the context key used to store the user session.
const UserKey contextKey = "user"

// UserSession holds the authenticated user's data for the current request.
type UserSession struct {
	ID         int64
	Username   string
	AvatarPath string
	CSRFToken  string
}

// AuthMiddleware verifies the session token and injects the user data (including avatar) into the request context.
func AuthMiddleware(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie("session_token")
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			var session UserSession
			var avatar sql.NullString

			// Check session validity and retrieve user details in one query
			err = db.QueryRow(`
				SELECT u.id, u.username, u.avatar_path 
				FROM users u 
				JOIN sessions s ON u.id = s.user_id 
				WHERE s.token = ? AND s.expires_at > CURRENT_TIMESTAMP`,
				cookie.Value).Scan(&session.ID, &session.Username, &avatar)

			if err == nil {
				if avatar.Valid {
					session.AvatarPath = avatar.String
				}
				session.CSRFToken = cookie.Value
				ctx := context.WithValue(r.Context(), UserKey, &session)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// If the token is invalid or expired, clear the cookie
			http.SetCookie(w, &http.Cookie{Name: "session_token", Value: "", Path: "/", MaxAge: -1})
			next.ServeHTTP(w, r)
		})
	}
}
