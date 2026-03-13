package forum

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"literary-lions/internal/middleware"
)

// PostVoteHandler manages upvotes and downvotes for stories.
func PostVoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			return
		}

		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			return
		}
		session := val.(*middleware.UserSession)

		if r.FormValue("csrf_token") != session.CSRFToken {
			http.Error(w, "Forbidden", 403)
			return
		}

		postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
		value, _ := strconv.Atoi(r.FormValue("value"))

		// DEV NOTE: We use ON CONFLICT to update the existing vote if the user changes it.
		// This requires the UNIQUE(user_id, post_id, comment_id) constraint in your migrations.sql.
		_, err := db.Exec(`
			INSERT INTO votes (user_id, post_id, vote_value) 
			VALUES (?, ?, ?)
			ON CONFLICT(user_id, post_id, comment_id) DO UPDATE SET vote_value = EXCLUDED.vote_value`,
			session.ID, postID, value)

		if err != nil {
			log.Printf("Vote Error (Post): %v", err)
			http.Error(w, "Internal Server Error", 500)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}

// CommentVoteHandler manages upvotes and downvotes for comments and replies.
func CommentVoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			return
		}

		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			return
		}
		session := val.(*middleware.UserSession)

		if r.FormValue("csrf_token") != session.CSRFToken {
			http.Error(w, "Forbidden", 403)
			return
		}

		commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
		value, _ := strconv.Atoi(r.FormValue("value"))

		_, err := db.Exec(`
			INSERT INTO votes (user_id, comment_id, vote_value) 
			VALUES (?, ?, ?)
			ON CONFLICT(user_id, post_id, comment_id) DO UPDATE SET vote_value = EXCLUDED.vote_value`,
			session.ID, commentID, value)

		if err != nil {
			log.Printf("Vote Error (Comment): %v", err)
			http.Error(w, "Internal Server Error", 500)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
