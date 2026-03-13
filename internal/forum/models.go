package forum

import (
	"strings"
	"time"

	"literary-lions/internal/middleware"
)

// FormatDate converts a database timestamp into a human-readable editorial format.
func FormatDate(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t, err = time.Parse("2006-01-02 15:04:05", raw)
		if err != nil {
			return strings.Split(raw, "T")[0]
		}
	}
	return t.Format("Jan 02, 2006")
}

// TemplateData is the master structure passed to all HTML templates.
type TemplateData struct {
	Title             string
	Posts             []Post
	Post              Post
	Comments          []Comment
	AuthenticatedUser *middleware.UserSession
	ErrorMessage      string
	CSRFToken         string
	Sort              string
	SearchQuery       string
	Profile           UserProfile
	ActiveTab         string
}

// UserProfile holds metadata for a specific member's dashboard.
type UserProfile struct {
	Username   string
	AvatarPath string
	JoinedAt   string
	TotalPosts int
	TotalLikes int
}

// Post represents a literary submission.
type Post struct {
	ID           int64
	AuthorID     int64
	AuthorName   string
	AvatarPath   string
	Title        string
	Content      string
	CategoryName string
	Likes        int
	Dislikes     int
	CreatedAt    string
}

// Comment represents a thought or a reply.
// DEV NOTE: ParentID is a pointer to handle NULLs for top-level comments.
type Comment struct {
	ID         int64
	PostID     int64
	AuthorID   int64
	ParentID   *int64 // Points to parent if this is a reply
	AuthorName string
	AvatarPath string
	Content    string
	Likes      int
	Dislikes   int
	CreatedAt  string
	Replies    []Comment // Holds the nested tree of replies
}
