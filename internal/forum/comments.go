package forum

import (
	"database/sql"
	"literary-lions/internal/middleware"
	"net/http"
	"strconv"
)

// GetCommentsByPostID retrieves all comments for a specific post.
func GetCommentsByPostID(db *sql.DB, currentUserID int64, postID int64) ([]CommentDTO, error) {
	query := `
	SELECT 
		c.id, c.post_id, u.username, c.content, strftime('%s', c.created_at),
		(SELECT COUNT(*) FROM votes WHERE comment_id = c.id AND vote_value = 1) AS likes,
        (SELECT COUNT(*) FROM votes WHERE comment_id = c.id AND vote_value = -1) AS dislikes
	FROM comments c
	JOIN users u ON c.author_id = u.id
	WHERE c.post_id = ?
	ORDER BY c.created_at ASC`

	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []CommentDTO
	for rows.Next() {
		var c CommentDTO
		// STUDENT NOTE: Updated to scan into Likes and Dislikes
		err := rows.Scan(&c.ID, &c.PostID, &c.AuthorName, &c.Content, &c.CreatedAt, &c.Likes, &c.Dislikes)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// CommentCreateHandler handles the submission of a new comment.
func CommentCreateHandler(db *sql.DB) http.HandlerFunc {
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

		r.ParseForm()
		postID, _ := strconv.ParseInt(r.Form.Get("post_id"), 10, 64)
		content := r.Form.Get("content")

		if content == "" {
			http.Redirect(w, r, r.Header.Get("Referer"), http.StatusBadRequest)
			return
		}

		query := `INSERT INTO comments (post_id, author_id, content) VALUES (?, ?, ?)`
		_, err := db.Exec(query, postID, user.ID, content)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/post/view?id="+strconv.FormatInt(postID, 10), http.StatusSeeOther)
	}
}
