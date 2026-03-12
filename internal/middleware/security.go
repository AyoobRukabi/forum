package middleware

import "net/http"

// SecurityHeaders adds critical protection headers to every response.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Prevent the browser from executing non-trusted scripts.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; object-src 'none';")
		
		// Prevent the site from being embedded in frames (Clickjacking protection).
		w.Header().Set("X-Frame-Options", "DENY")
		
		// Prevent the browser from "guessing" the content type.
		w.Header().Set("X-Content-Type-Options", "nosniff")

		next.ServeHTTP(w, r)
	})
}