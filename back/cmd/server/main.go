package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Alexestgrand/forumYnov/back/internal/auth"
	"github.com/Alexestgrand/forumYnov/back/internal/db"
	"github.com/Alexestgrand/forumYnov/back/internal/handlers"
)

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := envOrDefault("PORT", "8080")
	dbPath := envOrDefault("DB_PATH", filepath.Join("data", "forum.db"))
	templatesPath := envOrDefault("TEMPLATES_PATH", filepath.Join("front", "templates"))
	staticPath := envOrDefault("STATIC_PATH", filepath.Join("front", "static"))
	uploadsPath := filepath.Join(staticPath, "uploads")

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("impossible de creer le dossier data: %v", err)
	}
	if err := os.MkdirAll(uploadsPath, 0o755); err != nil {
		log.Fatalf("impossible de creer le dossier uploads: %v", err)
	}

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("impossible d'ouvrir la base: %v", err)
	}
	defer database.Close()

	tmpl, err := handlers.ParseTemplates(templatesPath)
	if err != nil {
		log.Fatalf("impossible de charger les templates: %v", err)
	}

	authService := &auth.Service{DB: database}
	h := handlers.New(database, authService, tmpl, uploadsPath)

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticPath))))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadsPath))))

	mux.HandleFunc("GET /{$}", h.Home)
	mux.HandleFunc("GET /login", h.LoginGet)
	mux.HandleFunc("POST /login", h.LoginPost)
	mux.HandleFunc("GET /register", h.RegisterGet)
	mux.HandleFunc("POST /register", h.RegisterPost)
	mux.HandleFunc("POST /logout", h.Logout)

	mux.HandleFunc("GET /posts/new", h.PostNew)
	mux.HandleFunc("POST /posts", h.PostCreate)
	mux.HandleFunc("GET /posts/{id}", h.PostView)
	mux.HandleFunc("GET /posts/{id}/edit", h.PostEditGet)
	mux.HandleFunc("POST /posts/{id}/edit", h.PostEditPost)
	mux.HandleFunc("POST /posts/{id}/delete", h.PostDelete)
	mux.HandleFunc("POST /posts/{id}/comments", h.CommentCreate)
	mux.HandleFunc("POST /posts/{id}/like", h.PostLike)
	mux.HandleFunc("POST /posts/{id}/dislike", h.PostDislike)

	mux.HandleFunc("GET /comments/{id}/edit", h.CommentEditGet)
	mux.HandleFunc("POST /comments/{id}/edit", h.CommentEditPost)
	mux.HandleFunc("POST /comments/{id}/delete", h.CommentDelete)
	mux.HandleFunc("POST /comments/{id}/like", h.CommentLike)
	mux.HandleFunc("POST /comments/{id}/dislike", h.CommentDislike)

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	log.Printf("Forum demarre sur http://0.0.0.0:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
