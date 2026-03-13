package forum

import (
	"database/sql"
	"log"
	"net/http"
	"strconv"

	"literary-lions/internal/middleware"
)

// GetCommentsByPostID retrieves all comments and builds the hierarchical reply tree.
func GetCommentsByPostID(db *sql.DB, userID, postID int64) ([]Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.author_id, c.parent_id, u.username, IFNULL(u.avatar_path, '') as avatar_path, c.content, c.created_at,
		(SELECT COUNT(*) FROM votes WHERE comment_id = c.id AND vote_value = 1) as likes,
		(SELECT COUNT(*) FROM votes WHERE comment_id = c.id AND vote_value = -1) as dislikes
		FROM comments c
		JOIN users u ON c.author_id = u.id
		WHERE c.post_id = ?
		ORDER BY c.created_at ASC`

	rows, err := db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allComments []Comment
	for rows.Next() {
		var c Comment
		var rawDate string
		var parentID sql.NullInt64

		err := rows.Scan(&c.ID, &c.PostID, &c.AuthorID, &parentID, &c.AuthorName, &c.AvatarPath, &c.Content, &rawDate, &c.Likes, &c.Dislikes)
		if err != nil {
			return nil, err
		}

		if parentID.Valid {
			c.ParentID = &parentID.Int64
		}
		c.CreatedAt = FormatDate(rawDate)
		allComments = append(allComments, c)
	}

	var threadedComments []Comment
	commentMap := make(map[int64]*Comment)

	for i := range allComments {
		commentMap[allComments[i].ID] = &allComments[i]
	}

	for i := range allComments {
		if allComments[i].ParentID != nil {
			if parent, exists := commentMap[*allComments[i].ParentID]; exists {
				parent.Replies = append(parent.Replies, allComments[i])
			}
		} else {
			threadedComments = append(threadedComments, allComments[i])
		}
	}

	return threadedComments, nil
}

// CommentCreateHandler handles the creation of top-level comments and nested replies.
func CommentCreateHandler(db *sql.DB) http.HandlerFunc {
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
		content := r.FormValue("content")

		var parentID interface{}
		parentIDStr := r.FormValue("parent_id")
		if parentIDStr != "" {
			if id, err := strconv.ParseInt(parentIDStr, 10, 64); err == nil {
				parentID = id
			}
		}

		if content == "" {
			return
		}

		_, err := db.Exec("INSERT INTO comments (post_id, author_id, parent_id, content) VALUES (?, ?, ?, ?)",
			postID, session.ID, parentID, content)

		if err != nil {
			log.Printf("Comment Creation Error: %v", err)
			http.Error(w, "Internal Server Error", 500)
			return
		}

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}

// DeleteCommentHandler allows authors to remove their discussion entries.
func DeleteCommentHandler(db *sql.DB) http.HandlerFunc {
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
			return
		}

		commentID := r.FormValue("comment_id")
		db.Exec("DELETE FROM comments WHERE id = ? AND author_id = ?", commentID, session.ID)

		http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
	}
}
