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
			// QA FIX: Graceful 403
			RenderError(w, r, http.StatusForbidden, "Invalid security token. Please try again.")
			return
		}

		postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
		value, _ := strconv.Atoi(r.FormValue("value"))

		var existingVoteID int64
		var existingVoteValue int
		err := db.QueryRow("SELECT id, vote_value FROM votes WHERE user_id = ? AND post_id = ?", session.ID, postID).Scan(&existingVoteID, &existingVoteValue)

		if err == sql.ErrNoRows {
			_, err = db.Exec("INSERT INTO votes (user_id, post_id, vote_value) VALUES (?, ?, ?)", session.ID, postID, value)
		} else if err == nil {
			if existingVoteValue == value {
				_, err = db.Exec("DELETE FROM votes WHERE id = ?", existingVoteID)
			} else {
				_, err = db.Exec("UPDATE votes SET vote_value = ? WHERE id = ?", value, existingVoteID)
			}
		}

		if err != nil && err != sql.ErrNoRows {
			log.Printf("Vote Error (Post): %v", err)
			// QA FIX: Graceful 500
			RenderError(w, r, http.StatusInternalServerError, "Failed to register your reaction. Please try again.")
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
			// QA FIX: Graceful 403
			RenderError(w, r, http.StatusForbidden, "Invalid security token. Please try again.")
			return
		}

		commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
		value, _ := strconv.Atoi(r.FormValue("value"))

		var existingVoteID int64
		var existingVoteValue int
		err := db.QueryRow("SELECT id, vote_value FROM votes WHERE user_id = ? AND comment_id = ?", session.ID, commentID).Scan(&existingVoteID, &existingVoteValue)

		if err == sql.ErrNoRows {
			_, err = db.Exec("INSERT INTO votes (user_id, comment_id, vote_value) VALUES (?, ?, ?)", session.ID, commentID, value)
		} else if err == nil {
			if existingVoteValue == value {
				_, err = db.Exec("DELETE FROM votes WHERE id = ?", existingVoteID)
			} else {
				_, err = db.Exec("UPDATE votes SET vote_value = ? WHERE id = ?", value, existingVoteID)
			}
		}

		if err != nil && err != sql.ErrNoRows {
			log.Printf("Vote Error (Comment): %v", err)
			// QA FIX: Graceful 500
			RenderError(w, r, http.StatusInternalServerError, "Failed to register your reaction. Please try again.")
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
