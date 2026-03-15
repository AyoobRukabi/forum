package forum

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"literary-lions/internal/middleware"
)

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

		// FOOLPROOF GO LOGIC: Check if vote exists first, bypassing SQLite NULL issues
		var existingVoteID int64
		err := db.QueryRow("SELECT id FROM votes WHERE user_id = ? AND post_id = ?", session.ID, postID).Scan(&existingVoteID)

		if err == sql.ErrNoRows {
			// Vote does not exist, insert a new one
			_, err = db.Exec("INSERT INTO votes (user_id, post_id, vote_value) VALUES (?, ?, ?)", session.ID, postID, value)
		} else if err == nil {
			// Vote exists, update the value
			_, err = db.Exec("UPDATE votes SET vote_value = ? WHERE id = ?", value, existingVoteID)
		}

		if err != nil {
			log.Printf("Vote Error (Post): %v", err)
			http.Error(w, "Internal Server Error", 500)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}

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

		var existingVoteID int64
		err := db.QueryRow("SELECT id FROM votes WHERE user_id = ? AND comment_id = ?", session.ID, commentID).Scan(&existingVoteID)

		if err == sql.ErrNoRows {
			_, err = db.Exec("INSERT INTO votes (user_id, comment_id, vote_value) VALUES (?, ?, ?)", session.ID, commentID, value)
		} else if err == nil {
			_, err = db.Exec("UPDATE votes SET vote_value = ? WHERE id = ?", value, existingVoteID)
		}

		if err != nil {
			log.Printf("Vote Error (Comment): %v", err)
			http.Error(w, "Internal Server Error", 500)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
