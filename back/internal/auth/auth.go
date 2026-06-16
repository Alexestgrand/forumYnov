package auth

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/Alexestgrand/forumYnov/back/internal/db"
	"github.com/Alexestgrand/forumYnov/back/internal/models"
	"golang.org/x/crypto/bcrypt"
)

const (
	SessionCookie = "forum_session"
	SessionTTL    = 24 * time.Hour
)

type Service struct {
	DB *db.DB
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (s *Service) Register(email, username, password string) (*models.User, error) {
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	return s.DB.CreateUser(email, username, hash)
}

func (s *Service) Login(email, password string) (*models.User, error) {
	user, hash, err := s.DB.GetUserByEmail(email)
	if err != nil {
		return nil, err
	}
	if !CheckPassword(hash, password) {
		return nil, db.ErrInvalidCredentials
	}
	return user, nil
}

func (s *Service) CreateSession(w http.ResponseWriter, userID string) error {
	if err := s.DB.DeleteUserSessions(userID); err != nil {
		return err
	}

	sessionID, err := newSessionID()
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(SessionTTL)
	if err := s.DB.CreateSession(sessionID, userID, expiresAt); err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Expires:  expiresAt,
		SameSite: http.SameSiteLaxMode,
	})
	return nil
}

func (s *Service) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(SessionCookie)
	if err == nil {
		_ = s.DB.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}

func (s *Service) CurrentUser(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie(SessionCookie)
	if err != nil {
		return nil, nil
	}

	userID, expiresAt, err := s.DB.GetSession(cookie.Value)
	if err != nil {
		return nil, nil
	}
	if time.Now().After(expiresAt) {
		_ = s.DB.DeleteSession(cookie.Value)
		return nil, nil
	}

	return s.DB.GetUserByID(userID)
}

func newSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
