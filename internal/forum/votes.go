package forum

import (
	"database/sql"
)

// TogglePostVote implements a 'smart' voting system.
// If the new vote is the same as the old one, it deletes the vote (undo).
// If it's different, it updates the vote (flip).
func TogglePostVote(db *sql.DB, userID, postID int64, value int) error {
	var existingValue int
	queryCheck := `SELECT vote_value FROM votes WHERE user_id = ? AND post_id = ?`
	
	err := db.QueryRow(queryCheck, userID, postID).Scan(&existingValue)
	
	if err == sql.ErrNoRows {
		// Case 1: No vote exists yet. Just insert it.
		insertQuery := `INSERT INTO votes (user_id, post_id, vote_value) VALUES (?, ?, ?)`
		_, err = db.Exec(insertQuery, userID, postID, value)
		return err
	} else if err != nil {
		return err
	}

	if existingValue == value {
		// Case 2: User clicked the same button again. Delete the vote.
		deleteQuery := `DELETE FROM votes WHERE user_id = ? AND post_id = ?`
		_, err = db.Exec(deleteQuery, userID, postID)
		return err
	} else {
		// Case 3: User changed their mind (e.g., from Like to Dislike). Update it.
		updateQuery := `UPDATE votes SET vote_value = ? WHERE user_id = ? AND post_id = ?`
		_, err = db.Exec(updateQuery, value, userID, postID)
		return err
	}
}