package forum

import "literary-lions/internal/middleware"

// TemplateData acts as a "bucket" for any data we want to show in our HTML.
// This makes it easy to pass info from our handlers to the browser.
type TemplateData struct {
	AuthenticatedUser *middleware.UserSession
	Posts             []PostDTO
	Post              *PostDTO
	// We can add more fields like 'Form' or 'FlashMessages' later.
}