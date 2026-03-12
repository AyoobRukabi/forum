package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"literary-lions/internal/auth"      // Handles password logic and sessions
	"literary-lions/internal/database"  // Handles SQLite connection and schema
	"literary-lions/internal/forum"     // Handles post logic and template rendering
	"literary-lions/internal/middleware" // Handles security headers and auth checks
)

func main() {
	// Step 1: Initialize the database connection.
	// We use the data/ folder to persist our SQLite file.
	db, err := database.InitDB("./data/forum.db")
	if err != nil {
		log.Fatalf("Critical: Could not initialize database: %v", err)
	}

	// Step 2: Execute the schema migrations.
	// This builds our tables (Users, Posts, Votes, etc.) if they don't exist.
	err = database.SetupSchema(db, "./internal/database/migrations.sql")
	if err != nil {
		log.Fatalf("Critical: Could not run migrations: %v", err)
	}

	// Step 3: Setup the Multiplexer (Router).
	mux := http.NewServeMux()

	// Home Route - Fetches posts and renders the landing page.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		// Fetch latest 10 posts using the Scientist's optimized query.
		posts, err := forum.GetPosts(db, 0, 10)
		if err != nil {
			log.Printf("Error fetching posts: %v", err)
			http.Error(w, "Internal Server Error", 500)
			return
		}
		data := forum.TemplateData{Posts: posts}
		forum.RenderTemplate(w, r, "home.page.tmpl", data)
	})

	// Signup Routes (GET to show form, POST to process data).
	mux.HandleFunc("/user/signup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			forum.RenderTemplate(w, r, "signup.page.tmpl", nil)
			return
		}
		auth.SignupHandler(db)(w, r)
	})

	// Login Routes (GET to show form, POST to process data).
	mux.HandleFunc("/user/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			forum.RenderTemplate(w, r, "login.page.tmpl", nil)
			return
		}
		auth.LoginHandler(db)(w, r)
	})

	// Step 4: Layer the Middleware.
	// We wrap our mux in the Auth check, then wrap that in Security Headers.
	handler := middleware.SecurityHeaders(middleware.AuthMiddleware(db)(mux))

	// Step 5: Configure the HTTP Server parameters.
	srv := &http.Server{
		Addr:         ":8080",
		Handler:      handler,
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Step 6: Graceful Shutdown Implementation.
	// This ensures SQLite finishes writes before the process exits.
	shutdownError := make(chan error)
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		s := <-quit

		log.Printf("Shutting down server... (Signal: %s)", s)

		// Create a 30-second context for the shutdown deadline.
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		err := srv.Shutdown(ctx)
		if err != nil {
			shutdownError <- err
		}

		// Close the DB connection pool.
		log.Println("Closing database connections...")
		db.Close()
		shutdownError <- nil
	}()

	// Step 7: Launch the Server.
	log.Printf("Starting server on http://localhost:8080")
	err = srv.ListenAndServe()
	if err != http.ErrServerClosed {
		log.Fatalf("Server crash: %v", err)
	}

	// Wait for the shutdown routine to finish.
	err = <-shutdownError
	if err != nil {
		log.Fatalf("Shutdown failed: %v", err)
	}

	log.Println("Server exited gracefully.")
}