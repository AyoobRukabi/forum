package forum

import (
	"database/sql"
)

// GetPosts retrieves a list of posts with all metadata in one query.
// It uses the Scientist's O(1) query dispatch to avoid N+1 issues.
func GetPosts(db *sql.DB, currentUserID int64, limit int) ([]PostDTO, error) {
	// The query uses subqueries to calculate scores and aggregate categories into JSON.
	query := `
	SELECT 
		p.id, 
		p.title, 
		p.content, 
		strftime('%s', p.created_at) AS created_at,
		u.username,
		(SELECT COALESCE(SUM(vote_value), 0) FROM votes WHERE post_id = p.id) AS total_score,
		(SELECT vote_value FROM votes WHERE post_id = p.id AND user_id = ?) AS user_vote,
		(
			SELECT JSON_GROUP_ARRAY(JSON_OBJECT('id', c.id, 'name', c.name))
			FROM categories c
			JOIN post_categories pc ON c.id = pc.category_id
			WHERE pc.post_id = p.id
		) AS categories_json
	FROM posts p
	JOIN users u ON p.author_id = u.id
	ORDER BY p.created_at DESC
	LIMIT ?;`

	rows, err := db.Query(query, currentUserID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []PostDTO
	for rows.Next() {
		var p PostDTO
		err := rows.Scan(
			&p.ID, 
			&p.Title, 
			&p.Content, 
			&p.CreatedAt, 
			&p.AuthorName, 
			&p.TotalScore, 
			&p.UserVote, 
			&p.CategoriesJSON,
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}

	return posts, nil
}
// CreatePost saves a new post and its categories using a transaction.
// We use a transaction to make sure the post and its categories are saved together.
func CreatePost(db *sql.DB, authorID int64, title, content string, categoryIDs []int64) (int64, error) {
	// Start the transaction.
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	// If anything fails, we roll back the changes so the DB stays clean.
	defer tx.Rollback()

	// 1. Insert the main post data.
	query := `INSERT INTO posts (author_id, title, content) VALUES (?, ?, ?)`
	result, err := tx.Exec(query, authorID, title, content)
	if err != nil {
		return 0, err
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	// 2. Link the post to each category in our junction table.
	categoryQuery := `INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`
	for _, catID := range categoryIDs {
		_, err := tx.Exec(categoryQuery, postID, catID)
		if err != nil {
			return 0, err
		}
	}

	// Commit the transaction to finalize the changes on disk.
	return postID, tx.Commit()
}