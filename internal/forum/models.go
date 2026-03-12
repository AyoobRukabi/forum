package forum

import (
	"encoding/json"
)

// PostDTO represents a single post as it comes out of the database.
// We use tags to map the SQL columns to our Go struct fields.
type PostDTO struct {
	ID             int64           `db:"id"`
	Title          string          `db:"title"`
	Content        string          `db:"content"`
	CreatedAt      int64           `db:"created_at"`
	AuthorName     string          `db:"username"`
	TotalScore     int64           `db:"total_score"`
	UserVote       *int            `db:"user_vote"`       // This is nil if the user hasn't voted.
	CategoriesJSON json.RawMessage `db:"categories_json"` // Raw JSON from SQLite for efficiency.
}

// CategoryDTO is used to unmarshal the individual categories from the JSON string.
type CategoryDTO struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}