package forum

import "literary-lions/internal/middleware"

// TemplateData holds all the data passed dynamically to our HTML templates.
// STUDENT NOTE: We added 'ErrorMessage' to smoothly pass validation errors to the UI (like "Username taken").
type TemplateData struct {
	Posts             []PostDTO
	Post              *PostDTO
	Comments          []CommentDTO
	AuthenticatedUser *middleware.UserSession
	ErrorMessage      string
}

// Category represents a forum tag.
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// PostDTO represents a post with all its relational data attached.
type PostDTO struct {
	ID             int64
	Title          string
	Content        string
	AuthorName     string
	CreatedAt      string
	Likes          int
	Dislikes       int
	UserVote       *int // 1 for Like, -1 for Dislike, nil for no vote
	Categories     []Category
	CategoriesJSON []byte // Used temporarily during SQL JSON extraction
}

// CommentDTO represents a comment with all its relational data attached.
type CommentDTO struct {
	ID         int64
	PostID     int64
	AuthorName string
	Content    string
	CreatedAt  string
	Likes      int
	Dislikes   int
}
