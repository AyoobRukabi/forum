package auth

import (
	"database/sql"
	"net/http"
	"time"
)

// SignupHandler manages the creation of new user accounts.
// We capture the username, email, and password from the form.
func SignupHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			// For now, if it's not a POST, we'll just send them back.
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Step 1: Parse the form data sent from the browser.
		err := r.ParseForm()
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		username := r.Form.Get("username")
		email := r.Form.Get("email")
		password := r.Form.Get("password")

		// Step 2: Hash the password using our pre-built logic.
		// This keeps us compliant with the Adversary's security rules.
		hash, err := HashPassword(password)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Step 3: Insert the user into the database.
		query := `INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)`
		_, err = db.Exec(query, username, email, hash)
		if err != nil {
			// This usually fails if the username or email is already taken.
			http.Error(w, "Username or email already exists", http.StatusConflict)
			return
		}

		// Success! Redirect to login.
		http.Redirect(w, r, "/user/login", http.StatusSeeOther)
	}
}

// LoginHandler verifies credentials and starts a new session.
func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		// Step 1: Look up the user by email.
		var id int64
		var hash string
		query := `SELECT id, password_hash FROM users WHERE email = ?`
		err := db.QueryRow(query, email).Scan(&id, &hash)
		if err != nil {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// Step 2: Compare the provided password with the stored hash.
		if !CheckPasswordHash(password, hash) {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// Step 3: Create a session in the DB and get the UUID token.
		token, err := CreateSession(db, id)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		// Step 4: Set the session cookie with the Adversary's security flags.
		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    token,
			Path:     "/",
			Expires:  time.Now().Add(24 * time.Hour),
			HttpOnly: true,                    // Protect against XSS
			SameSite: http.SameSiteStrictMode, // Protect against CSRF
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// LogoutHandler destroys the session and clears the browser cookie.
func LogoutHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only allow POST for logout to prevent CSRF logout attacks.
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Get the session token from the cookie.
		cookie, err := r.Cookie("session_token")
		if err == nil {
			// Delete the session from our database.
			query := `DELETE FROM sessions WHERE id = ?`
			db.Exec(query, cookie.Value)
		}

		// Instruct the browser to delete the cookie by setting MaxAge to -1.
		http.SetCookie(w, &http.Cookie{
			Name:   "session_token",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
