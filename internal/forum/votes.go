package forum

import (
	"database/sql"
	"literary-lions/internal/middleware"
	"net/http"
	"strconv"
)

// TogglePostVote implements the 'smart' voting logic.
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

// PostVoteHandler manages the HTTP lifecycle for voting.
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
			http.Error(w, "Internal Server Error", 500)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
