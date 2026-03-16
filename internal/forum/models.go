package forum

import (
	"strings"
	"time"

	"literary-lions/internal/middleware"
)

func FormatDate(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t, err = time.Parse("2006-01-02 15:04:05", raw)
		if err != nil {
			return strings.Split(raw, "T")[0]
		}
	}
	return t.Format("Jan 02, 2006 at 03:04 PM")
}

type TemplateData struct {
	Title             string
	Posts             []Post
	Post              Post
	Comments          []Comment
	AuthenticatedUser *middleware.UserSession
	ErrorMessage      string
	ErrorCode         int // QA FIX: Added to support graceful error pages
	CSRFToken         string
	Sort              string
	SearchQuery       string
	Profile           UserProfile
	ActiveTab         string
}

type UserProfile struct {
	Username   string
	AvatarPath string
	JoinedAt   string
	TotalPosts int
	TotalLikes int
}

type Post struct {
	ID         int64
	AuthorID   int64
	AuthorName string
	AvatarPath string
	Title      string
	Content    string
	Categories []string
	Likes      int
	Dislikes   int
	CreatedAt  string
}

type Comment struct {
	ID         int64
	PostID     int64
	AuthorID   int64
	ParentID   *int64
	AuthorName string
	AvatarPath string
	Content    string
	Likes      int
	Dislikes   int
	CreatedAt  string
	Replies    []Comment
}
