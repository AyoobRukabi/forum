package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"literary-lions/internal/auth"
	"literary-lions/internal/database"
	"literary-lions/internal/forum"
	"literary-lions/internal/middleware"
)

func main() {
	// Initialize the database connection.
	db, err := database.InitDB("./data/forum.db")
	if err != nil {
		log.Fatalf("Critical Error: Database failed: %v", err)
	}

	// Run schema migrations.
	err = database.SetupSchema(db, "./internal/database/migrations.sql")
	if err != nil {
		log.Fatalf("Critical Error: Migration failed: %v", err)
	}

	// Setup the HTTP Router.
	mux := http.NewServeMux()

	// ---------------------------------------------------------
	// Route: Home Page
	// ---------------------------------------------------------
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		// Extract user from context if they are logged in
		var authUser *middleware.UserSession
		if val := r.Context().Value(middleware.UserKey); val != nil {
			u := val.(middleware.UserSession)
			authUser = &u
		}

		var uid int64
		if authUser != nil {
			uid = authUser.ID
		}

		posts, _ := forum.GetPosts(db, uid, 10)

		// Pass the data cleanly
		data := forum.TemplateData{
			Posts:             posts,
			AuthenticatedUser: authUser,
		}
		forum.RenderTemplate(w, r, "home.page.tmpl", data)
	})

	// ---------------------------------------------------------
	// Routes: Authentication
	// ---------------------------------------------------------
	mux.HandleFunc("/user/signup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			// Extract user to maintain navbar state even on auth pages
			var authUser *middleware.UserSession
			if val := r.Context().Value(middleware.UserKey); val != nil {
				u := val.(middleware.UserSession)
				authUser = &u
			}
			// FIX: Pass TemplateData instead of nil
			forum.RenderTemplate(w, r, "signup.page.tmpl", forum.TemplateData{AuthenticatedUser: authUser})
			return
		}
		auth.SignupHandler(db)(w, r)
	})

	mux.HandleFunc("/user/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			var authUser *middleware.UserSession
			if val := r.Context().Value(middleware.UserKey); val != nil {
				u := val.(middleware.UserSession)
				authUser = &u
			}
			// FIX: Pass TemplateData instead of nil
			forum.RenderTemplate(w, r, "login.page.tmpl", forum.TemplateData{AuthenticatedUser: authUser})
			return
		}
		auth.LoginHandler(db)(w, r)
	})

	mux.HandleFunc("/user/logout", auth.LogoutHandler(db))

	// ---------------------------------------------------------
	// Routes: Forum & Comments
	// ---------------------------------------------------------
	mux.HandleFunc("/post/create", forum.CreatePostHandler(db))

	mux.HandleFunc("/post/view", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 64)
		if err != nil {
			http.NotFound(w, r)
			return
		}

		var authUser *middleware.UserSession
		if val := r.Context().Value(middleware.UserKey); val != nil {
			u := val.(middleware.UserSession)
			authUser = &u
		}
		var uid int64
		if authUser != nil {
			uid = authUser.ID
		}

		post, _ := forum.GetPostByID(db, uid, id)
		comments, _ := forum.GetCommentsByPostID(db, uid, id)

		forum.RenderTemplate(w, r, "post.page.tmpl", forum.TemplateData{
			Post:              post,
			Comments:          comments,
			AuthenticatedUser: authUser,
		})
	})

	mux.HandleFunc("/post/vote", forum.PostVoteHandler(db))
	mux.HandleFunc("/comment/create", forum.CommentCreateHandler(db))

	// Layer Security and Auth Middleware
	handler := middleware.SecurityHeaders(middleware.AuthMiddleware(db)(mux))

	// Server Configuration
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Graceful Shutdown
	shutdownError := make(chan error)
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		log.Printf("Shutting down... (Signal: %s)", s)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := srv.Shutdown(ctx)
		if err != nil {
			shutdownError <- err
		}

		db.Close()
		shutdownError <- nil
	}()

	// Launch
	log.Printf("Starting server on http://localhost:8080")
	err = srv.ListenAndServe()
	if err != http.ErrServerClosed {
		log.Fatalf("Server crash: %v", err)
	}
	<-shutdownError
	log.Println("Server exited cleanly.")
}
