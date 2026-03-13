package forum

import (
	"database/sql"
	"literary-lions/internal/middleware"
	"net/http"
	"strconv"
)

// CreateComment persists a new comment to the database.
func CreateComment(db *sql.DB, authorID, postID int64, content string) error {
	query := `INSERT INTO comments (author_id, post_id, content) VALUES (?, ?, ?)`
	_, err := db.Exec(query, authorID, postID, content)
	return err
}

// GetCommentsByPostID fetches all comments for a post, including their total scores.
func GetCommentsByPostID(db *sql.DB, currentUserID, postID int64) ([]CommentDTO, error) {
	query := `
	SELECT 
		c.id, c.content, u.username, strftime('%s', c.created_at),
		(SELECT COALESCE(SUM(vote_value), 0) FROM votes WHERE comment_id = c.id) AS total_score,
		(SELECT vote_value FROM votes WHERE comment_id = c.id AND user_id = ?) AS user_vote
	FROM comments c
	JOIN users u ON c.author_id = u.id
	WHERE c.post_id = ?
	ORDER BY c.created_at ASC`

	rows, err := db.Query(query, currentUserID, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []CommentDTO
	for rows.Next() {
		var c CommentDTO
		err := rows.Scan(&c.ID, &c.Content, &c.AuthorName, &c.CreatedAt, &c.TotalScore, &c.UserVote)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// CommentCreateHandler handles the submission of the comment form.
func CommentCreateHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			http.Error(w, "You must be logged in to comment", http.StatusUnauthorized)
			return
		}
		user := val.(middleware.UserSession)

		postID, _ := strconv.ParseInt(r.FormValue("post_id"), 10, 64)
		content := r.FormValue("content")

		if content == "" {
			http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
			return
		}

		err := CreateComment(db, user.ID, postID, content)
		if err != nil {
			http.Error(w, "Internal Server Error", 500)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
