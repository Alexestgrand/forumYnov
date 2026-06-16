package handlers

import (
	"net/http"
	"strings"

	"github.com/Alexestgrand/forumYnov/back/internal/db"
	"github.com/Alexestgrand/forumYnov/back/internal/models"
)

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		h.renderError(w, http.StatusNotFound, page("Page introuvable", "", ""))
		return
	}

	user := h.currentUser(r)
	categories, err := h.DB.ListCategories()
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	filters := models.FilterState{
		Category: r.URL.Query().Get("category"),
		Mine:     r.URL.Query().Get("mine") == "1",
		Liked:    r.URL.Query().Get("liked") == "1",
	}

	dbFilters := db.PostFilters{CategorySlug: filters.Category}
	if filters.Mine && user != nil {
		dbFilters.AuthorID = user.ID
	}
	if filters.Liked && user != nil {
		dbFilters.LikedByUserID = user.ID
	}

	posts, err := h.DB.ListPosts(dbFilters)
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	data := h.withUser(page("Accueil", "", ""), user)
	data.Categories = categories
	data.Posts = posts
	data.Filters = filters
	h.render(w, "home.html", data)
}

func (h *Handler) LoginGet(w http.ResponseWriter, r *http.Request) {
	if h.currentUser(r) != nil {
		redirect(w, r, "/")
		return
	}
	h.render(w, "login.html", page("Connexion", "", ""))
}

func (h *Handler) LoginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.renderError(w, http.StatusBadRequest, page("Connexion", "Formulaire invalide.", ""))
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	user, err := h.Auth.Login(email, password)
	if err != nil {
		data := page("Connexion", "E-mail ou mot de passe incorrect.", "")
		data.Form.Email = email
		h.render(w, "login.html", data)
		return
	}

	if err := h.Auth.CreateSession(w, user.ID); err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/")
}

func (h *Handler) RegisterGet(w http.ResponseWriter, r *http.Request) {
	if h.currentUser(r) != nil {
		redirect(w, r, "/")
		return
	}
	h.render(w, "register.html", page("Inscription", "", ""))
}

func (h *Handler) RegisterPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.renderError(w, http.StatusBadRequest, page("Inscription", "Formulaire invalide.", ""))
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	data := page("Inscription", "", "")
	data.Form = models.AuthForm{Email: email, Username: username}

	if len(username) < 3 {
		data.Error = "Le nom d'utilisateur doit contenir au moins 3 caracteres."
		h.render(w, "register.html", data)
		return
	}
	if len(password) < 6 {
		data.Error = "Le mot de passe doit contenir au moins 6 caracteres."
		h.render(w, "register.html", data)
		return
	}

	user, err := h.Auth.Register(email, username, password)
	if err != nil {
		if err == db.ErrEmailTaken {
			data.Error = "Cette adresse e-mail est deja utilisee."
		} else {
			data.Error = "Impossible de creer le compte."
		}
		h.render(w, "register.html", data)
		return
	}

	if err := h.Auth.CreateSession(w, user.ID); err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/")
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	h.Auth.Logout(w, r)
	redirect(w, r, "/")
}
