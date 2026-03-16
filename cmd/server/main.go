package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"literary-lions/internal/auth"
	"literary-lions/internal/database"
	"literary-lions/internal/forum"
	"literary-lions/internal/middleware"
)

func main() {
	// STUDENT NOTE: Create the avatars directory physically on the server so uploads don't crash
	os.MkdirAll("./ui/static/uploads/avatars", os.ModePerm)

	// Ensure your InitDB appends "?_foreign_keys=on" to the connection string
	db, err := database.InitDB("./data/forum.db")
	if err != nil {
		log.Fatalf("Critical Error: Database failed to initialize: %v", err)
	}

	// Double check enforcement
	db.Exec("PRAGMA foreign_keys = ON;")

	err = database.SetupSchema(db, "./internal/database/migrations.sql")
	if err != nil {
		log.Fatalf("Critical Error: Migration failed: %v", err)
	}

	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			db.Exec("DELETE FROM sessions WHERE expires_at < CURRENT_TIMESTAMP")
		}
	}()

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static"))
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			// QA FIX: Graceful 404 Error instead of plain text
			forum.RenderError(w, r, http.StatusNotFound, "The parchment you are looking for has been lost to the ages.")
			return
		}
		if val := r.Context().Value(middleware.UserKey); val != nil {
			http.Redirect(w, r, "/feed", http.StatusSeeOther)
			return
		}
		tmpl, err := template.ParseFiles("./ui/html/welcome.page.tmpl")
		if err == nil {
			tmpl.Execute(w, nil)
		}
	})

	mux.HandleFunc("/feed", func(w http.ResponseWriter, r *http.Request) {
		var authUser *middleware.UserSession
		if val := r.Context().Value(middleware.UserKey); val != nil {
			authUser = val.(*middleware.UserSession)
		}
		var uid int64
		if authUser != nil {
			uid = authUser.ID
		}

		filter := r.URL.Query().Get("filter")
		filterIDStr := r.URL.Query().Get("id")
		sort := r.URL.Query().Get("sort")
		search := r.URL.Query().Get("search")
		if sort == "" {
			sort = "newest"
		}

		var filterID int64
		if filterIDStr != "" {
			filterID, _ = strconv.ParseInt(filterIDStr, 10, 64)
		}

		posts, _ := forum.GetPosts(db, uid, 50, filter, filterID, sort, search)
		forum.RenderTemplate(w, r, "home.page.tmpl", forum.TemplateData{Posts: posts, AuthenticatedUser: authUser, Sort: sort, SearchQuery: search})
	})

	mux.HandleFunc("/user/signup", auth.SignupHandler(db))
	mux.HandleFunc("/user/login", auth.LoginHandler(db))
	mux.HandleFunc("/user/logout", auth.LogoutHandler(db))
	mux.HandleFunc("/user/profile", auth.ProfileHandler(db))

	// NEW ROUTES
	mux.HandleFunc("/user/avatar", auth.UploadAvatarHandler(db))
	mux.HandleFunc("/user/delete", auth.DeleteAccountHandler(db))
	mux.HandleFunc("/post/delete", forum.DeletePostHandler(db))
	mux.HandleFunc("/comment/delete", forum.DeleteCommentHandler(db))

	mux.HandleFunc("/post/create", forum.CreatePostHandler(db))
	mux.HandleFunc("/post/view", auth.ViewPostHandler(db))
	mux.HandleFunc("/post/vote", forum.PostVoteHandler(db))
	mux.HandleFunc("/comment/create", forum.CommentCreateHandler(db))
	mux.HandleFunc("/comment/vote", forum.CommentVoteHandler(db))

	handler := middleware.SecurityHeaders(middleware.AuthMiddleware(db)(mux))

	srv := &http.Server{Addr: ":8080", Handler: handler, IdleTimeout: time.Minute, ReadTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}

	log.Printf("Literary Lions Server starting on http://localhost:8080")
	srv.ListenAndServe()
}
