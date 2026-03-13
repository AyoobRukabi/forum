package auth

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"literary-lions/internal/forum"
)

// SignupHandler manages the creation of new user accounts.
// STUDENT NOTE: Upgraded to catch DB constraints and render our UI templates with error messages instead of plain text!
func SignupHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Handle the initial page load
		if r.Method == http.MethodGet {
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{})
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Step 1: Parse the form data sent from the browser.
		err := r.ParseForm()
		if err != nil {
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{ErrorMessage: "Invalid form data."})
			return
		}

		username := r.Form.Get("username")
		email := r.Form.Get("email")
		password := r.Form.Get("password")

		if username == "" || email == "" || password == "" {
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{ErrorMessage: "All fields are required."})
			return
		}

		// Step 2: Hash the password using our pre-built logic.
		hash, err := HashPassword(password)
		if err != nil {
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{ErrorMessage: "Internal server error."})
			return
		}

		// Step 3: Insert the user into the database.
		query := `INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)`
		_, err = db.Exec(query, username, email, hash)
		if err != nil {
			// STUDENT NOTE: Catching the UNIQUE constraint failure cleanly
			if strings.Contains(err.Error(), "UNIQUE constraint failed") {
				forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{ErrorMessage: "Username or email is already taken."})
				return
			}
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{ErrorMessage: "Database error during registration."})
			return
		}

		// Success! Redirect to login.
		http.Redirect(w, r, "/user/login", http.StatusSeeOther)
	}
}

// LoginHandler verifies credentials and starts a new session.
func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Handle the initial page load
		if r.Method == http.MethodGet {
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{})
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseForm()
		if err != nil {
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{ErrorMessage: "Invalid form data."})
			return
		}

		email := r.Form.Get("email")
		password := r.Form.Get("password")

		// Step 1: Look up the user by email.
		var id int64
		var hash string
		query := `SELECT id, password_hash FROM users WHERE email = ?`
		err = db.QueryRow(query, email).Scan(&id, &hash)
		if err != nil {
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{ErrorMessage: "Invalid email or password."})
			return
		}

		// Step 2: Compare the provided password with the stored hash.
		if !CheckPasswordHash(password, hash) {
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{ErrorMessage: "Invalid email or password."})
			return
		}

		// Step 3: Create a session in the DB and get the UUID token.
		token, err := CreateSession(db, id)
		if err != nil {
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{ErrorMessage: "Failed to create session."})
			return
		}

		// Step 4: Set the session cookie with the security flags.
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
