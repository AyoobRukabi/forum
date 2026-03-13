package forum

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

// RenderTemplate is our centralized HTML generator.
// It parses the base layout first, then injects the specific page content into it.
// This ensures our Security Headers and Auth logic are always wrapped around every page.
// We keep this function isolated here to adhere to the Single Responsibility Principle.
func RenderTemplate(w http.ResponseWriter, r *http.Request, page string, data interface{}) {
	// Define the slice of files required to build the complete Document Object Model (DOM).
	files := []string{
		"./ui/html/base.layout.tmpl",
		fmt.Sprintf("./ui/html/%s", page),
	}

	// Parse the files from the disk into the template engine.
	ts, err := template.ParseFiles(files...)
	if err != nil {
		// Log the EXACT parsing error to the terminal so we can debug syntax issues quickly.
		// Example: If we forget a closing {{end}} in our HTML, this will catch it.
		log.Printf("Template Parse Error in %s: %v", page, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Execute the "base" template, passing in our TemplateData bucket.
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		// Log execution errors (e.g., trying to call a struct field that doesn't exist).
		log.Printf("Template Execute Error in %s: %v", page, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
