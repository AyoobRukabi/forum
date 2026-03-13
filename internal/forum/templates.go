package forum

import (
	"html/template"
	"net/http"
	"path/filepath"
)

// RenderTemplate handles the parsing and execution of our Parchment UI templates.
// STUDENT NOTE: We sync the CSRFToken from the session to TemplateData here
// to ensure it is always accessible in forms.
func RenderTemplate(w http.ResponseWriter, r *http.Request, name string, data TemplateData) {
	if data.AuthenticatedUser != nil {
		data.CSRFToken = data.AuthenticatedUser.CSRFToken
	}

	lp := filepath.Join("ui", "html", "base.layout.tmpl")
	pp := filepath.Join("ui", "html", name)

	tmpl, err := template.ParseFiles(lp, pp)
	if err != nil {
		println("CRITICAL: Template Parse Error:", err.Error())
		http.Error(w, "Internal Server Error", 500)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		// Log but don't write header again to avoid superfluous log errors
		println("Execute Error in "+name+":", err.Error())
	}
}
