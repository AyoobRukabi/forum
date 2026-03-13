package forum

import (
	"encoding/json"
)

// PostDTO represents a post with its metadata and category list.
// Using a Data Transfer Object (DTO) helps us separate database models from UI models.
type PostDTO struct {
	ID             int64           `db:"id"`
	Title          string          `db:"title"`
	Content        string          `db:"content"`
	CreatedAt      string          `db:"created_at"` // Stored as a Unix timestamp string
	AuthorName     string          `db:"username"`
	TotalScore     int64           `db:"total_score"`
	UserVote       *int            `db:"user_vote"`
	CategoriesJSON json.RawMessage `db:"categories_json"` // Raw JSON from the SQLite aggregation
	Categories     []CategoryDTO   // Parsed slice of categories for the HTML template
}

// CategoryDTO represents a single category tag attached to a post.
type CategoryDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// CommentDTO represents a single response to a post.
type CommentDTO struct {
	ID         int64  `db:"id"`
	Content    string `db:"content"`
	AuthorName string `db:"username"`
	CreatedAt  string `db:"created_at"`
	TotalScore int64  `db:"total_score"`
	UserVote   *int   `db:"user_vote"` // Tracks if the current active user liked/disliked this
}

// TemplateData is our master data bucket for the frontend.
// I bundled everything the UI might need in here so we only pass one object to the template engine.
type TemplateData struct {
	AuthenticatedUser interface{}  // Holds middleware.UserSession, using interface to avoid cyclic imports
	Posts             []PostDTO    // Used for the homepage feed
	Post              *PostDTO     // Used for the single post detail view
	Comments          []CommentDTO // Used for the discussion thread
}
