package handlers

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Alexestgrand/forumYnov/back/internal/db"
	"github.com/Alexestgrand/forumYnov/back/internal/models"
	"github.com/google/uuid"
)

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/gif":  ".gif",
}

func (h *Handler) PostNew(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	categories, err := h.DB.ListCategories()
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	data := h.withUser(page("Nouveau post", "", ""), user)
	data.Categories = categories
	h.render(w, "post_form.html", data)
}

func (h *Handler) PostCreate(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	if err := r.ParseMultipartForm(20 << 20); err != nil {
		h.renderPostFormError(w, r, user, "", "Formulaire invalide ou image trop volumineuse.", nil)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categoryIDs := r.Form["categories"]

	if title == "" || content == "" {
		h.renderPostFormError(w, r, user, "", "Titre et contenu obligatoires.", categoryIDs)
		return
	}
	if len(categoryIDs) == 0 {
		h.renderPostFormError(w, r, user, "", "Selectionnez au moins une categorie.", categoryIDs)
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		h.renderPostFormError(w, r, user, "", "Une image est obligatoire pour creer un post.", categoryIDs)
		return
	}
	defer file.Close()

	imagePath, err := h.saveImage(file, header)
	if err != nil {
		h.renderPostFormError(w, r, user, "", err.Error(), categoryIDs)
		return
	}

	postID, err := h.DB.CreatePost(user.ID, title, content, imagePath, categoryIDs)
	if err != nil {
		h.renderPostFormError(w, r, user, "", "Impossible de creer le post.", categoryIDs)
		return
	}
	redirect(w, r, "/posts/"+postID)
}

func (h *Handler) PostView(w http.ResponseWriter, r *http.Request) {
	postID := r.PathValue("id")
	user := h.currentUser(r)

	post, err := h.DB.GetPost(postID, userID(user))
	if err != nil {
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Post introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	comments, err := h.DB.ListComments(postID, userID(user))
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	data := h.withUser(page(post.Title, "", ""), user)
	data.Post = *post
	data.Comments = comments
	h.render(w, "post_view.html", data)
}

func (h *Handler) PostEditGet(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	postID := r.PathValue("id")
	post, err := h.DB.GetPost(postID, user.ID)
	if err != nil {
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Post introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	if !post.IsAuthor {
		h.renderError(w, http.StatusForbidden, page("Acces refuse", "Vous ne pouvez modifier que vos propres posts.", ""))
		return
	}

	selected := map[string]bool{}
	for _, c := range post.Categories {
		selected[c.ID] = true
	}
	categories, err := h.DB.ListCategoriesWithSelection(selected)
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	data := h.withUser(page("Modifier le post", "", ""), user)
	data.Post = *post
	data.Categories = categories
	h.render(w, "post_form.html", data)
}

func (h *Handler) PostEditPost(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	postID := r.PathValue("id")
	post, err := h.DB.GetPost(postID, user.ID)
	if err != nil {
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Post introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	if !post.IsAuthor {
		h.renderError(w, http.StatusForbidden, page("Acces refuse", "", ""))
		return
	}

	if err := r.ParseMultipartForm(20 << 20); err != nil {
		h.renderPostFormError(w, r, user, postID, "Formulaire invalide ou image trop volumineuse.", nil)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categoryIDs := r.Form["categories"]

	if title == "" || content == "" {
		h.renderPostFormError(w, r, user, postID, "Titre et contenu obligatoires.", categoryIDs)
		return
	}
	if len(categoryIDs) == 0 {
		h.renderPostFormError(w, r, user, postID, "Selectionnez au moins une categorie.", categoryIDs)
		return
	}

	file, header, err := r.FormFile("image")
	keepImage := err != nil
	var imagePath string
	if !keepImage {
		defer file.Close()
		imagePath, err = h.saveImage(file, header)
		if err != nil {
			h.renderPostFormError(w, r, user, postID, err.Error(), categoryIDs)
			return
		}
	}

	if err := h.DB.UpdatePost(postID, user.ID, title, content, imagePath, categoryIDs, keepImage); err != nil {
		if err == db.ErrForbidden {
			h.renderError(w, http.StatusForbidden, page("Acces refuse", "", ""))
			return
		}
		h.renderPostFormError(w, r, user, postID, "Impossible de modifier le post.", categoryIDs)
		return
	}
	redirect(w, r, "/posts/"+postID)
}

func (h *Handler) PostDelete(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	postID := r.PathValue("id")
	if err := h.DB.DeletePost(postID, user.ID); err != nil {
		if err == db.ErrForbidden {
			h.renderError(w, http.StatusForbidden, page("Acces refuse", "", ""))
			return
		}
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Post introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/")
}

func (h *Handler) PostLike(w http.ResponseWriter, r *http.Request) {
	h.togglePostReaction(w, r, 1)
}

func (h *Handler) PostDislike(w http.ResponseWriter, r *http.Request) {
	h.togglePostReaction(w, r, -1)
}

func (h *Handler) togglePostReaction(w http.ResponseWriter, r *http.Request, value int) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	postID := r.PathValue("id")
	if err := h.DB.EnsurePostAccess(postID); err != nil {
		h.renderError(w, http.StatusNotFound, page("Post introuvable", "", ""))
		return
	}
	if err := h.DB.TogglePostReaction(postID, user.ID, value); err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/posts/"+postID)
}

func (h *Handler) renderPostFormError(w http.ResponseWriter, r *http.Request, user *models.User, postID, message string, selectedIDs []string) {
	selected := map[string]bool{}
	for _, id := range selectedIDs {
		selected[id] = true
	}
	categories, _ := h.DB.ListCategoriesWithSelection(selected)

	data := h.withUser(page("Post", message, ""), user)
	data.Categories = categories
	data.Post.Title = r.FormValue("title")
	data.Post.Content = r.FormValue("content")
	if postID != "" {
		data.Post.ID = postID
	}
	h.render(w, "post_form.html", data)
}

func (h *Handler) saveImage(file multipart.File, header *multipart.FileHeader) (string, error) {
	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("fichier illisible")
	}

	contentType := http.DetectContentType(buf[:n])
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		ext = strings.ToLower(filepath.Ext(header.Filename))
		switch ext {
		case ".jpg", ".jpeg":
			ext = ".jpg"
		case ".png", ".gif":
		default:
			return "", fmt.Errorf("format d'image non autorise (JPEG, PNG, GIF uniquement)")
		}
	}

	filename := uuid.NewString() + ext
	path := filepath.Join(h.Uploads, filename)

	out, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("impossible d'enregistrer l'image")
	}
	defer out.Close()

	if _, err := out.Write(buf[:n]); err != nil {
		return "", fmt.Errorf("impossible d'enregistrer l'image")
	}
	if _, err := io.Copy(out, file); err != nil {
		return "", fmt.Errorf("impossible d'enregistrer l'image")
	}

	return filename, nil
}

func userID(user *models.User) string {
	if user == nil {
		return ""
	}
	return user.ID
}
