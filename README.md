# 📚 Literary Lions Forum

![Go](https://img.shields.io/badge/Go-1.22-blue)
![SQLite](https://img.shields.io/badge/Database-SQLite-lightgrey)
![Docker](https://img.shields.io/badge/Container-Docker-blue)
![License](https://img.shields.io/badge/License-Educational-green)

A modern **web discussion forum** built for the **Literary Lions Book
Club**.\
The platform allows readers to create posts, comment on discussions,
react to content, and organize conversations by category.

The goal of the project is to transform traditional **paper-based book
club discussions** into a structured and searchable **online forum**.

------------------------------------------------------------------------

# 🚀 Quick Start

## Clone the repository

    git clone https://gitea.kood.tech/abderahmanenouari/forum.git
    cd literary-lions

## Run locally

    go mod tidy
    go run ./cmd/server/main.go

Open your browser:

    http://localhost:8080

------------------------------------------------------------------------

# 🐳 Run With Docker

### Build the image

    docker build -t literary-lions-forum .

### Run the container

    docker run -p 8080:8080 --name literary-lions literary-lions-forum

Open:

    http://localhost:8080

------------------------------------------------------------------------

# ✨ Features

## Core Features

-   User registration and login
-   Secure password hashing with **bcrypt**
-   Cookie-based authentication sessions
-   UUID session tokens
-   Create posts
-   Comment on posts
-   Nested comment replies
-   Assign categories to posts
-   Like and dislike posts
-   Like and dislike comments
-   Public browsing without login
-   Filter posts by category
-   Filter posts by user
-   Filter liked posts

## Bonus Features

-   User profile pages
-   Avatar uploads
-   Search discussions
-   Delete posts
-   Delete comments

------------------------------------------------------------------------

# 🧱 Tech Stack

  Layer              Technology
  ------------------ -------------------------
  Backend            Go
  Database           SQLite
  Authentication     Cookies + UUID Sessions
  Security           bcrypt password hashing
  Frontend           HTML templates
  Styling            CSS
  Containerization   Docker

------------------------------------------------------------------------

# 🗄 Database Design

Main database tables:

    users
    sessions
    posts
    comments
    categories
    post_categories
    votes

## Relationships

-   One user → many posts
-   One user → many comments
-   One user → many sessions
-   One post → many comments
-   One post → many categories
-   One category → many posts
-   One user → many votes
-   One comment → optional parent comment

------------------------------------------------------------------------

# 🧩 Entity Relationship Diagram

Add the ERD image to:

    docs/erd.png

Example:

    docs/
       erd.png

------------------------------------------------------------------------

# 📁 Project Structure

    literary-lions/
    │
    ├── cmd/
    │   └── server/
    │       └── main.go
    │
    ├── internal/
    │   ├── auth/
    │   ├── database/
    │   │   ├── db.go
    │   │   ├── migrations.sql
    │   │   └── setup.go
    │   ├── forum/
    │   └── middleware/
    │
    ├── ui/
    │   ├── html/
    │   └── static/
    │
    ├── data/
    │
    ├── Dockerfile
    ├── .dockerignore
    ├── go.mod
    ├── go.sum
    └── README.md

This structure follows recommended **Go project layout practices**
using:

-   `cmd/` for application entrypoints
-   `internal/` for private application packages
-   `ui/` for templates and static assets

------------------------------------------------------------------------

# 🔐 Authentication & Security

Security features included in the project:

-   bcrypt password hashing
-   UUID session tokens
-   Cookie-based session storage
-   Session expiration
-   CSRF protection
-   Middleware security headers

------------------------------------------------------------------------

# 🔎 Filtering & Forum Logic

Users can browse and filter discussions using:

-   Categories
-   Their own posts
-   Liked posts
-   Search keywords
-   Sorting order:
    -   newest
    -   oldest
    -   most liked

------------------------------------------------------------------------

# 📚 Default Categories

The forum is seeded with default categories:

-   Fantasy
-   Horror
-   Sci‑Fi
-   Non‑Fiction
-   Poetry
-   Mystery
-   Romance
-   Drama

------------------------------------------------------------------------

# 📸 Screenshots

You can include screenshots for reviewers.

Example structure:

    docs/
       homepage.png
       post-page.png
       erd.png

Example:

    ![Homepage](docs/homepage.png)

------------------------------------------------------------------------

# 🧪 Review Demonstration

During project review you should demonstrate:

-   User registration
-   Login authentication
-   Password hashing behavior
-   Session creation
-   Post creation
-   Comment creation
-   Like/dislike functionality
-   Category filtering
-   Docker build and run
-   Database schema explanation

------------------------------------------------------------------------

# ⚠️ Challenges Faced

Typical challenges encountered during development:

-   SQLite configuration with Docker
-   Managing relational database structure
-   Implementing nested comments
-   Session cookie management
-   Template rendering errors
-   Keeping Docker images lightweight

------------------------------------------------------------------------

# 🔮 Possible Improvements

Future improvements could include:

-   Pagination for posts
-   Stronger vote constraints
-   Better server-side validation
-   Avatar upload validation
-   Improved error handling
-   Non-root Docker runtime user
-   Search result highlighting

------------------------------------------------------------------------

# 📄 Known Limitations

-   Vote constraints could be stronger at database level
-   Some handlers could improve error handling
-   Avatar upload validation should be stricter in production



------------------------------------------------------------------------

# 📜 License

This project was created for **educational purposes** as part of a
programming school assignment.
