package middleware

import "net/http"

// SecurityHeaders applies baseline protection against common web attacks.
// STUDENT NOTE: We use 'nosniff' to prevent MIME-sniffing and 'deny' for frames
// to prevent clickjacking on our parchment UI.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "deny")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		next.ServeHTTP(w, r)
	})
}
