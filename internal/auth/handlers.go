package auth

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"literary-lions/internal/forum"
	"literary-lions/internal/middleware"
)

// SignupHandler manages the registration of new members.
func SignupHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{})
			return
		}

		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")

		// QA FIX: Strictly prevent blank spaces bypassing HTML requirements
		if strings.TrimSpace(username) == "" || strings.TrimSpace(email) == "" || strings.TrimSpace(password) == "" {
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{
				ErrorMessage: "All fields are required and cannot be blank.",
			})
			return
		}

		hash, err := HashPassword(password)
		if err != nil {
			// QA FIX: Graceful 500
			forum.RenderError(w, r, http.StatusInternalServerError, "A critical error occurred while securing your password.")
			return
		}

		_, err = db.Exec("INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)", username, email, hash)
		if err != nil {
			log.Printf("Signup Error: %v", err)
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{
				ErrorMessage: "User already exists or database error.",
			})
			return
		}
		http.Redirect(w, r, "/user/login", http.StatusSeeOther)
	}
}

// LoginHandler validates credentials and issues a session cookie.
func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{})
			return
		}

		email := r.FormValue("email")
		password := r.FormValue("password")

		var id int64
		var hash string
		err := db.QueryRow("SELECT id, password_hash FROM users WHERE email = ?", email).Scan(&id, &hash)
		if err != nil || !CheckPasswordHash(password, hash) {
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{
				ErrorMessage: "Invalid email or password",
			})
			return
		}

		token, err := CreateSession(db, id)
		if err != nil {
			// QA FIX: Graceful 500
			forum.RenderError(w, r, http.StatusInternalServerError, "Failed to create a session token. The library is currently unavailable.")
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    token,
			Path:     "/",
			Expires:  time.Now().Add(24 * time.Hour),
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
		})
		http.Redirect(w, r, "/feed", http.StatusSeeOther)
	}
}

// LogoutHandler destroys the session and clears the cookie.
func LogoutHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err == nil {
			db.Exec("DELETE FROM sessions WHERE token = ?", cookie.Value)
		}
		http.SetCookie(w, &http.Cookie{Name: "session_token", Value: "", Path: "/", MaxAge: -1})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// ProfileHandler displays the member's personal information and stories.
func ProfileHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			http.Redirect(w, r, "/user/login", http.StatusSeeOther)
			return
		}
		session := val.(*middleware.UserSession)

		tab := r.URL.Query().Get("tab")
		if tab == "" {
			tab = "posts"
		}

		var profile forum.UserProfile
		profile.Username = session.Username
		profile.AvatarPath = session.AvatarPath

		var rawJoined string
		db.QueryRow("SELECT created_at FROM users WHERE id = ?", session.ID).Scan(&rawJoined)
		profile.JoinedAt = forum.FormatDate(rawJoined)

		db.QueryRow("SELECT COUNT(*) FROM posts WHERE author_id = ?", session.ID).Scan(&profile.TotalPosts)
		db.QueryRow("SELECT COUNT(*) FROM votes v JOIN posts p ON v.post_id = p.id WHERE p.author_id = ? AND v.vote_value = 1", session.ID).Scan(&profile.TotalLikes)

		var posts []forum.Post
		if tab == "liked" {
			posts, _ = forum.GetPosts(db, session.ID, 50, "liked", session.ID, "newest", "")
		} else {
			posts, _ = forum.GetPosts(db, session.ID, 50, "author", session.ID, "newest", "")
		}

		forum.RenderTemplate(w, r, "profile.page.tmpl", forum.TemplateData{
			AuthenticatedUser: session, Posts: posts, Profile: profile, ActiveTab: tab,
		})
	}
}

// UploadAvatarHandler manages profile picture file uploads.
func UploadAvatarHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			return
		}
		session := val.(*middleware.UserSession)

		// Set max upload size to 5MB
		r.ParseMultipartForm(5 << 20)
		file, handler, err := r.FormFile("avatar")
		if err != nil {
			return
		}
		defer file.Close()

		// Generate a unique filename using timestamp to prevent caching issues
		filename := fmt.Sprintf("user_%d_%d%s", session.ID, time.Now().Unix(), filepath.Ext(handler.Filename))
		savePath := "./ui/static/uploads/avatars/" + filename
		dbPath := "/static/uploads/avatars/" + filename

		dst, err := os.Create(savePath)
		if err != nil {
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err == nil {
			db.Exec("UPDATE users SET avatar_path = ? WHERE id = ?", dbPath, session.ID)
		}

		http.Redirect(w, r, "/user/profile", http.StatusSeeOther)
	}
}

// DeleteAccountHandler removes the member and their history from the library.
func DeleteAccountHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			return
		}
		session := val.(*middleware.UserSession)

		if r.FormValue("csrf_token") != session.CSRFToken {
			// QA FIX: Graceful 403
			forum.RenderError(w, r, http.StatusForbidden, "Invalid security token. Please try again.")
			return
		}

		db.Exec("DELETE FROM users WHERE id = ?", session.ID)
		http.SetCookie(w, &http.Cookie{Name: "session_token", Value: "", Path: "/", MaxAge: -1})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// ViewPostHandler renders a specific story and its discussions.
func ViewPostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			// QA FIX: Graceful 404
			forum.RenderError(w, r, http.StatusNotFound, "We couldn't find the story you're looking for.")
			return
		}

		var authUser *middleware.UserSession
		if val := r.Context().Value(middleware.UserKey); val != nil {
			authUser = val.(*middleware.UserSession)
		}
		var uid int64
		if authUser != nil {
			uid = authUser.ID
		}

		post, err := forum.GetPostByID(db, uid, id)
		if err != nil {
			// QA FIX: Graceful 404
			forum.RenderError(w, r, http.StatusNotFound, "This manuscript may have been deleted or never existed.")
			return
		}
		comments, _ := forum.GetCommentsByPostID(db, uid, id)

		forum.RenderTemplate(w, r, "post.page.tmpl", forum.TemplateData{
			Post: post, Comments: comments, AuthenticatedUser: authUser,
		})
	}
}
