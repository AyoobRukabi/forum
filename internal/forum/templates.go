package forum

import (
	"html/template"
	"net/http"
	"path/filepath"

	"literary-lions/internal/middleware"
)

// RenderTemplate handles the parsing and execution of our Parchment UI templates.
func RenderTemplate(w http.ResponseWriter, r *http.Request, name string, data TemplateData) {
	if data.AuthenticatedUser != nil {
		data.CSRFToken = data.AuthenticatedUser.CSRFToken
	}

	lp := filepath.Join("ui", "html", "base.layout.tmpl")
	pp := filepath.Join("ui", "html", name)

	tmpl, err := template.ParseFiles(lp, pp)
	if err != nil {
		println("CRITICAL: Template Parse Error:", err.Error())
		// Fallback if the template system itself is broken
		http.Error(w, "Internal Server Error", 500)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		println("Execute Error in "+name+":", err.Error())
	}
}

// RenderError creates a graceful HTML error page instead of raw text.
func RenderError(w http.ResponseWriter, r *http.Request, status int, message string) {
	w.WriteHeader(status) // Send the proper 404, 400, or 500 status code to the browser

	var authUser *middleware.UserSession
	if val := r.Context().Value(middleware.UserKey); val != nil {
		authUser = val.(*middleware.UserSession)
	}

	data := TemplateData{
		ErrorCode:         status,
		ErrorMessage:      message,
		AuthenticatedUser: authUser,
	}

	if data.AuthenticatedUser != nil {
		data.CSRFToken = data.AuthenticatedUser.CSRFToken
	}

	lp := filepath.Join("ui", "html", "base.layout.tmpl")
	ep := filepath.Join("ui", "html", "error.page.tmpl")

	tmpl, err := template.ParseFiles(lp, ep)
	if err != nil {
		http.Error(w, message, status) // Absolute fallback
		return
	}

	tmpl.ExecuteTemplate(w, "base", data)
}
