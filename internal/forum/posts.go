package forum

import (
	"database/sql"
	"encoding/json"
	"literary-lions/internal/middleware"
	"log"
	"net/http"
	"strconv"
)

// GetPosts retrieves a list of posts with all metadata.
// STUDENT NOTE: Replaced total_score with separate likes and dislikes subqueries.
func GetPosts(db *sql.DB, currentUserID int64, limit int, filter string, filterID int64) ([]PostDTO, error) {
	baseQuery := `
    SELECT 
        p.id, p.title, p.content, strftime('%s', p.created_at) AS created_at, u.username,
        (SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = 1) AS likes,
        (SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = -1) AS dislikes,
        (SELECT vote_value FROM votes WHERE post_id = p.id AND user_id = ?) AS user_vote,
        (
            SELECT JSON_GROUP_ARRAY(JSON_OBJECT('id', c.id, 'name', c.name))
            FROM categories c
            JOIN post_categories pc ON c.id = pc.category_id
            WHERE pc.post_id = p.id
        ) AS categories_json
    FROM posts p
    JOIN users u ON p.author_id = u.id`

	var args []interface{}
	args = append(args, currentUserID)

	if filter == "category" {
		baseQuery += ` JOIN post_categories filter_pc ON p.id = filter_pc.post_id WHERE filter_pc.category_id = ?`
		args = append(args, filterID)
	} else if filter == "author" {
		baseQuery += ` WHERE p.author_id = ?`
		args = append(args, filterID)
	} else if filter == "liked" {
		baseQuery += ` JOIN votes filter_v ON p.id = filter_v.post_id WHERE filter_v.user_id = ? AND filter_v.vote_value = 1`
		args = append(args, filterID)
	}

	baseQuery += ` ORDER BY p.created_at DESC LIMIT ?;`
	args = append(args, limit)

	rows, err := db.Query(baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []PostDTO
	for rows.Next() {
		var p PostDTO
		var categoriesStr string
		var userVote sql.NullInt64

		// Scanning into p.Likes and p.Dislikes
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.AuthorName, &p.Likes, &p.Dislikes, &userVote, &categoriesStr)
		if err != nil {
			log.Printf("CRITICAL SCAN ERROR in GetPosts: %v", err)
			return nil, err
		}

		if userVote.Valid {
			val := int(userVote.Int64)
			p.UserVote = &val
		}
		if categoriesStr != "" && categoriesStr != "[]" {
			json.Unmarshal([]byte(categoriesStr), &p.Categories)
		}

		posts = append(posts, p)
	}
	return posts, nil
}

// GetPostByID fetches a specific post and its metadata.
func GetPostByID(db *sql.DB, currentUserID int64, postID int64) (*PostDTO, error) {
	query := `
	SELECT 
		p.id, p.title, p.content, strftime('%s', p.created_at), u.username,
		(SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = 1) AS likes,
        (SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = -1) AS dislikes,
		(SELECT vote_value FROM votes WHERE post_id = p.id AND user_id = ?) AS user_vote,
		(
			SELECT JSON_GROUP_ARRAY(JSON_OBJECT('id', c.id, 'name', c.name))
			FROM categories c
			JOIN post_categories pc ON c.id = pc.category_id
			WHERE pc.post_id = p.id
		) AS categories_json
	FROM posts p
	JOIN users u ON p.author_id = u.id
	WHERE p.id = ?`

	var p PostDTO
	var categoriesStr string
	var userVote sql.NullInt64

	err := db.QueryRow(query, currentUserID, postID).Scan(
		&p.ID, &p.Title, &p.Content, &p.CreatedAt, &p.AuthorName, &p.Likes, &p.Dislikes, &userVote, &categoriesStr,
	)
	if err != nil {
		return nil, err
	}

	if userVote.Valid {
		val := int(userVote.Int64)
		p.UserVote = &val
	}
	if categoriesStr != "" && categoriesStr != "[]" {
		json.Unmarshal([]byte(categoriesStr), &p.Categories)
	}
	return &p, nil
}

// CreatePost saves a new post and its categories using a transaction.
func CreatePost(db *sql.DB, authorID int64, title, content string, categoryIDs []int64) (int64, error) {
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	query := `INSERT INTO posts (author_id, title, content) VALUES (?, ?, ?)`
	result, err := tx.Exec(query, authorID, title, content)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	categoryQuery := `INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`
	for _, catID := range categoryIDs {
		_, err := tx.Exec(categoryQuery, postID, catID)
		if err != nil {
			return 0, err
		}
	}

	return postID, tx.Commit()
}

// CreatePostHandler manages the HTTP lifecycle for creating a new post.
func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		user := val.(middleware.UserSession)

		if r.Method == http.MethodGet {
			RenderTemplate(w, r, "create.page.tmpl", TemplateData{AuthenticatedUser: &user})
			return
		}

		if r.Method == http.MethodPost {
			r.ParseForm()
			title := r.Form.Get("title")
			content := r.Form.Get("content")
			categoryStrs := r.Form["categories"]

			var categoryIDs []int64
			for _, s := range categoryStrs {
				id, _ := strconv.ParseInt(s, 10, 64)
				categoryIDs = append(categoryIDs, id)
			}

			_, err := CreatePost(db, user.ID, title, content, categoryIDs)
			if err != nil {
				log.Printf("Database Error during CreatePost: %v", err)
				http.Error(w, "Internal Server Error", 500)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

// PostViewHandler displays a single post.
func PostViewHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")
		postID, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		var currentUserID int64
		var authUser *middleware.UserSession
		if val := r.Context().Value(middleware.UserKey); val != nil {
			u := val.(middleware.UserSession)
			authUser = &u
			currentUserID = u.ID
		}

		post, err := GetPostByID(db, currentUserID, postID)
		if err != nil {
			log.Printf("Database Error fetching Post ID %d: %v", postID, err)
			http.NotFound(w, r)
			return
		}

		RenderTemplate(w, r, "post.page.tmpl", TemplateData{
			Post:              post,
			AuthenticatedUser: authUser,
		})
	}
}
