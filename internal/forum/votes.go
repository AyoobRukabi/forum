package forum

import (
	"database/sql"
	"literary-lions/internal/middleware"
	"net/http"
	"strconv"
)

// ==========================================================
// POST VOTING LOGIC
// ==========================================================

// TogglePostVote implements the 'smart' voting logic for Posts.
func TogglePostVote(db *sql.DB, userID, postID int64, value int) error {
	var existingValue int
	queryCheck := `SELECT vote_value FROM votes WHERE user_id = ? AND post_id = ?`

	err := db.QueryRow(queryCheck, userID, postID).Scan(&existingValue)

	if err == sql.ErrNoRows {
		insertQuery := `INSERT INTO votes (user_id, post_id, vote_value) VALUES (?, ?, ?)`
		_, err = db.Exec(insertQuery, userID, postID, value)
		return err
	} else if err != nil {
		return err
	}

	if existingValue == value {
		deleteQuery := `DELETE FROM votes WHERE user_id = ? AND post_id = ?`
		_, err = db.Exec(deleteQuery, userID, postID)
		return err
	} else {
		updateQuery := `UPDATE votes SET vote_value = ? WHERE user_id = ? AND post_id = ?`
		_, err = db.Exec(updateQuery, value, userID, postID)
		return err
	}
}

// PostVoteHandler manages the HTTP lifecycle for voting on Posts.
func PostVoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		user := val.(middleware.UserSession)

		postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
		voteValue, _ := strconv.Atoi(r.FormValue("value"))

		err := TogglePostVote(db, user.ID, postID, voteValue)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}

// ==========================================================
// COMMENT VOTING LOGIC
// ==========================================================

// ToggleCommentVote implements the exact same XOR logic, but targets the comment_id column.
func ToggleCommentVote(db *sql.DB, userID, commentID int64, value int) error {
	var existingValue int
	queryCheck := `SELECT vote_value FROM votes WHERE user_id = ? AND comment_id = ?`

	err := db.QueryRow(queryCheck, userID, commentID).Scan(&existingValue)

	if err == sql.ErrNoRows {
		insertQuery := `INSERT INTO votes (user_id, comment_id, vote_value) VALUES (?, ?, ?)`
		_, err = db.Exec(insertQuery, userID, commentID, value)
		return err
	} else if err != nil {
		return err
	}

	if existingValue == value {
		deleteQuery := `DELETE FROM votes WHERE user_id = ? AND comment_id = ?`
		_, err = db.Exec(deleteQuery, userID, commentID)
		return err
	} else {
		updateQuery := `UPDATE votes SET vote_value = ? WHERE user_id = ? AND comment_id = ?`
		_, err = db.Exec(updateQuery, value, userID, commentID)
		return err
	}
}

// CommentVoteHandler manages the HTTP lifecycle for voting on Comments.
func CommentVoteHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		user := val.(middleware.UserSession)

		commentID, _ := strconv.ParseInt(r.FormValue("comment_id"), 10, 64)
		voteValue, _ := strconv.Atoi(r.FormValue("value"))

		err := ToggleCommentVote(db, user.ID, commentID, voteValue)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
