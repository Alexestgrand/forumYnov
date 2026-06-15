package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// Serveur stub minimal : sert le front et affiche la page d'accueil.
// Le coéquipier backend remplacera cette logique par les handlers métier.

type User struct {
	ID       string
	Username string
	Email    string
}

type Category struct {
	ID       string
	Name     string
	Slug     string
	Selected bool
}

type PostPreview struct {
	ID           string
	Title        string
	Excerpt      string
	AuthorName   string
	CreatedAt    string
	ImageURL     string
	LikeCount    int
	DislikeCount int
	CommentCount int
	Categories   []Category
}

type FilterState struct {
	Category string
	Mine     bool
	Liked    bool
}

type PageData struct {
	Title       string
	User        *User
	Error       string
	Success     string
	StubNotice  string
	Categories  []Category
	Posts       []PostPreview
	Filters     FilterState
	Form        map[string]string
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := envOrDefault("PORT", "8080")
	templatesPath := envOrDefault("TEMPLATES_PATH", filepath.Join("front", "templates"))
	staticPath := envOrDefault("STATIC_PATH", filepath.Join("front", "static"))

	tmpl, err := parseTemplates(templatesPath)
	if err != nil {
		log.Fatalf("impossible de charger les templates: %v", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticPath))))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(filepath.Join(staticPath, "uploads")))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			renderError(w, tmpl, http.StatusNotFound, "404.html", page("Page introuvable", "", ""))
			return
		}
		data := PageData{
			Title: "Accueil",
			StubNotice: "Mode stub : le backend métier n'est pas encore branché. " +
				"Cette page permet de valider le front et Docker.",
			Categories: demoCategories(),
			Posts:      []PostPreview{},
			Filters:    FilterState{},
		}
		render(w, tmpl, "home.html", data)
	})

	mux.HandleFunc("/login", stubPage(tmpl, "login.html", "Connexion"))
	mux.HandleFunc("/register", stubPage(tmpl, "register.html", "Inscription"))

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, "ok")
	})

	// Routes métier : renvoient 503 tant que le backend n'est pas implémenté
	stubRoutes := []string{
		"/logout", "/posts", "/posts/new",
	}
	for _, route := range stubRoutes {
		mux.HandleFunc(route, notImplemented)
	}

	log.Printf("Forum stub démarré sur http://0.0.0.0:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func parseTemplates(root string) (*template.Template, error) {
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(path) == ".html" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return template.ParseFiles(files...)
}

func page(title, errMsg, okMsg string) PageData {
	return PageData{Title: title, Error: errMsg, Success: okMsg, Form: map[string]string{}}
}

func stubPage(tmpl *template.Template, name, title string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			notImplemented(w, r)
			return
		}
		render(w, tmpl, name, page(title, "", ""))
	}
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusServiceUnavailable)
	fmt.Fprint(w, "Route non implémentée — en attente du backend Go.")
}

func render(w http.ResponseWriter, tmpl *template.Template, name string, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("erreur template %s: %v", name, err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
	}
}

func renderError(w http.ResponseWriter, tmpl *template.Template, code int, name string, data PageData) {
	w.WriteHeader(code)
	render(w, tmpl, name, data)
}

func demoCategories() []Category {
	return []Category{
		{ID: "1", Name: "Général", Slug: "general"},
		{ID: "2", Name: "Technologie", Slug: "technologie"},
		{ID: "3", Name: "Aide", Slug: "aide"},
	}
}
