package handlers

import (
	"net/http"
	"strings"

	"github.com/Alexestgrand/forumYnov/back/internal/db"
)

func (h *Handler) CommentCreate(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	postID := r.PathValue("id")
	if err := h.DB.EnsurePostAccess(postID); err != nil {
		h.renderError(w, http.StatusNotFound, page("Post introuvable", "", ""))
		return
	}

	if err := r.ParseForm(); err != nil {
		h.renderError(w, http.StatusBadRequest, page("Erreur", "Formulaire invalide.", ""))
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		redirect(w, r, "/posts/"+postID)
		return
	}

	if err := h.DB.CreateComment(postID, user.ID, content); err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/posts/"+postID)
}

func (h *Handler) CommentEditGet(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	commentID := r.PathValue("id")
	comment, ownerID, postID, err := h.DB.GetComment(commentID)
	if err != nil {
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Commentaire introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	if ownerID != user.ID {
		h.renderError(w, http.StatusForbidden, page("Acces refuse", "", ""))
		return
	}

	post, err := h.DB.GetPost(postID, user.ID)
	if err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	data := h.withUser(page("Modifier le commentaire", "", ""), user)
	data.Comment = *comment
	data.Post = *post
	h.render(w, "comment_form.html", data)
}

func (h *Handler) CommentEditPost(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	commentID := r.PathValue("id")
	_, ownerID, postID, err := h.DB.GetComment(commentID)
	if err != nil {
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Commentaire introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	if ownerID != user.ID {
		h.renderError(w, http.StatusForbidden, page("Acces refuse", "", ""))
		return
	}

	if err := r.ParseForm(); err != nil {
		h.renderError(w, http.StatusBadRequest, page("Erreur", "Formulaire invalide.", ""))
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		redirect(w, r, "/posts/"+postID)
		return
	}

	if err := h.DB.UpdateComment(commentID, user.ID, content); err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/posts/"+postID)
}

func (h *Handler) CommentDelete(w http.ResponseWriter, r *http.Request) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	commentID := r.PathValue("id")
	_, ownerID, postID, err := h.DB.GetComment(commentID)
	if err != nil {
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Commentaire introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	if ownerID != user.ID {
		h.renderError(w, http.StatusForbidden, page("Acces refuse", "", ""))
		return
	}

	if err := h.DB.DeleteComment(commentID, user.ID); err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/posts/"+postID)
}

func (h *Handler) CommentLike(w http.ResponseWriter, r *http.Request) {
	h.toggleCommentReaction(w, r, 1)
}

func (h *Handler) CommentDislike(w http.ResponseWriter, r *http.Request) {
	h.toggleCommentReaction(w, r, -1)
}

func (h *Handler) toggleCommentReaction(w http.ResponseWriter, r *http.Request, value int) {
	user := h.requireUser(w, r)
	if user == nil {
		return
	}

	commentID := r.PathValue("id")
	_, _, postID, err := h.DB.GetComment(commentID)
	if err != nil {
		if err == db.ErrNotFound {
			h.renderError(w, http.StatusNotFound, page("Commentaire introuvable", "", ""))
			return
		}
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}

	if err := h.DB.ToggleCommentReaction(commentID, user.ID, value); err != nil {
		h.renderError(w, http.StatusInternalServerError, page("Erreur serveur", "", ""))
		return
	}
	redirect(w, r, "/posts/"+postID)
}
