package forum

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"literary-lions/internal/middleware"
)

// GetPosts retrieves a list of stories based on filters (category, author, likes).
func GetPosts(db *sql.DB, currentUserID int64, limit int, filter string, filterID int64, sort string, searchQuery string) ([]Post, error) {
	baseQuery := `
    SELECT 
        p.id, p.author_id, u.username, IFNULL(u.avatar_path, '') as avatar_path, 
        p.title, p.content, p.created_at,
        IFNULL(GROUP_CONCAT(cat.name, '||'), 'General') as category_names,
        (SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = 1) AS likes,
        (SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = -1) AS dislikes
    FROM posts p
    JOIN users u ON p.author_id = u.id
    LEFT JOIN post_categories pc ON p.id = pc.post_id
    LEFT JOIN categories cat ON pc.category_id = cat.id
    WHERE 1=1`

	var args []interface{}

	if filter == "category" {
		baseQuery += ` AND pc.category_id = ?`
		args = append(args, filterID)
	} else if filter == "author" {
		baseQuery += ` AND p.author_id = ?`
		args = append(args, filterID)
	} else if filter == "liked" {
		baseQuery += ` AND p.id IN (SELECT post_id FROM votes WHERE user_id = ? AND vote_value = 1)`
		args = append(args, filterID)
	}

	if searchQuery != "" {
		baseQuery += ` AND (p.title LIKE ? OR p.content LIKE ?)`
		wildcard := "%" + searchQuery + "%"
		args = append(args, wildcard, wildcard)
	}

	baseQuery += ` GROUP BY p.id`

	if sort == "oldest" {
		baseQuery += ` ORDER BY p.created_at ASC LIMIT ?`
	} else if sort == "liked" {
		baseQuery += ` ORDER BY likes DESC, p.created_at DESC LIMIT ?`
	} else {
		baseQuery += ` ORDER BY p.created_at DESC LIMIT ?`
	}

	args = append(args, limit)

	rows, err := db.Query(baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		var rawDate string
		var rawCategories string
		err := rows.Scan(&p.ID, &p.AuthorID, &p.AuthorName, &p.AvatarPath, &p.Title, &p.Content, &rawDate, &rawCategories, &p.Likes, &p.Dislikes)
		if err != nil {
			return nil, err
		}

		p.CreatedAt = FormatDate(rawDate)
		if rawCategories != "" {
			p.Categories = strings.Split(rawCategories, "||")
		}
		posts = append(posts, p)
	}
	return posts, nil
}

// GetPostByID retrieves a single story for the detailed view.
func GetPostByID(db *sql.DB, userID, postID int64) (Post, error) {
	var p Post
	var rawDate string
	var rawCategories string
	query := `
    SELECT 
        p.id, p.author_id, u.username, IFNULL(u.avatar_path, '') as avatar_path, 
        p.title, p.content, p.created_at,
        IFNULL(GROUP_CONCAT(cat.name, '||'), 'General') as category_names,
        (SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = 1) AS likes,
        (SELECT COUNT(*) FROM votes WHERE post_id = p.id AND vote_value = -1) AS dislikes
    FROM posts p
    JOIN users u ON p.author_id = u.id
    LEFT JOIN post_categories pc ON p.id = pc.post_id
    LEFT JOIN categories cat ON pc.category_id = cat.id
    WHERE p.id = ?
    GROUP BY p.id`

	err := db.QueryRow(query, postID).Scan(
		&p.ID, &p.AuthorID, &p.AuthorName, &p.AvatarPath, &p.Title, &p.Content, &rawDate, &rawCategories, &p.Likes, &p.Dislikes,
	)

	if err == nil {
		p.CreatedAt = FormatDate(rawDate)
		if rawCategories != "" {
			p.Categories = strings.Split(rawCategories, "||")
		}
	}
	return p, err
}

// CreatePostHandler manages the creation of new manuscripts.
func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		val := r.Context().Value(middleware.UserKey)
		if val == nil {
			http.Redirect(w, r, "/user/login", http.StatusSeeOther)
			return
		}
		session := val.(*middleware.UserSession)

		if r.Method == http.MethodGet {
			// DEV NOTE: Fixed the bug here by removing the "forum." prefix
			RenderTemplate(w, r, "create.page.tmpl", TemplateData{AuthenticatedUser: session})
			return
		}

		if r.Method == http.MethodPost {
			if r.FormValue("csrf_token") != session.CSRFToken {
				return
			}
			title := r.FormValue("title")
			content := r.FormValue("content")
			categoryStrs := r.Form["categories"]

			// QA FIX: Block empty titles or content (including just spaces)
			if strings.TrimSpace(title) == "" || strings.TrimSpace(content) == "" {
				http.Redirect(w, r, "/post/create", http.StatusSeeOther)
				return
			}

			tx, _ := db.Begin()
			res, _ := tx.Exec("INSERT INTO posts (author_id, title, content) VALUES (?, ?, ?)", session.ID, title, content)
			postID, _ := res.LastInsertId()

			for _, s := range categoryStrs {
				cid, _ := strconv.ParseInt(s, 10, 64)
				tx.Exec("INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)", postID, cid)
			}
			tx.Commit()
			http.Redirect(w, r, "/feed", http.StatusSeeOther)
		}
	}
}

// DeletePostHandler securely removes a story and all its associated content.
func DeletePostHandler(db *sql.DB) http.HandlerFunc {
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

		postID := r.FormValue("post_id")
		db.Exec("DELETE FROM posts WHERE id = ? AND author_id = ?", postID, session.ID)
		http.Redirect(w, r, "/feed", http.StatusSeeOther)
	}
}
