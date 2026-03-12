package forum

import (
	"fmt"
	"html/template"
	"net/http"
)

// RenderTemplate parses the base layout and the specific page to show.
// It acts as the final gate before data reaches the user's eyes.
func RenderTemplate(w http.ResponseWriter, r *http.Request, page string, data interface{}) {
	// We define the files we need to build the full page.
	files := []string{
		"./ui/html/base.layout.tmpl",
		fmt.Sprintf("./ui/html/%s", page),
	}

	// Parse the files from the disk.
	ts, err := template.ParseFiles(files...)
	if err != nil {
		// Log the error for the dev, but show a generic 500 to the user.
		http.Error(w, "Internal Server Error", 500)
		return
	}

	// Execute the "base" template which then calls the "main" content.
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		http.Error(w, "Internal Server Error", 500)
	}
}