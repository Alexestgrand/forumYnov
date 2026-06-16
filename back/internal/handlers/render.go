package handlers

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/Alexestgrand/forumYnov/back/internal/auth"
	"github.com/Alexestgrand/forumYnov/back/internal/db"
	"github.com/Alexestgrand/forumYnov/back/internal/models"
)

type Handler struct {
	DB       *db.DB
	Auth     *auth.Service
	Tmpl     *template.Template
	Uploads  string
}

func New(database *db.DB, authService *auth.Service, tmpl *template.Template, uploadsDir string) *Handler {
	return &Handler{
		DB:      database,
		Auth:    authService,
		Tmpl:    tmpl,
		Uploads: uploadsDir,
	}
}

func ParseTemplates(root string) (*template.Template, error) {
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

func (h *Handler) currentUser(r *http.Request) *models.User {
	user, err := h.Auth.CurrentUser(r)
	if err != nil {
		log.Printf("session: %v", err)
		return nil
	}
	return user
}

func (h *Handler) requireUser(w http.ResponseWriter, r *http.Request) *models.User {
	user := h.currentUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return nil
	}
	return user
}

func (h *Handler) render(w http.ResponseWriter, name string, data models.PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.Tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
		http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
	}
}

func (h *Handler) renderError(w http.ResponseWriter, code int, data models.PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	name := "404.html"
	if code >= 500 {
		name = "500.html"
	}
	if err := h.Tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
	}
}

func page(title, errMsg, okMsg string) models.PageData {
	return models.PageData{Title: title, Error: errMsg, Success: okMsg}
}

func (h *Handler) withUser(data models.PageData, user *models.User) models.PageData {
	data.User = user
	return data
}

func redirect(w http.ResponseWriter, r *http.Request, path string) {
	http.Redirect(w, r, path, http.StatusSeeOther)
}
