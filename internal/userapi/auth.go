package userapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
	"golang.org/x/crypto/bcrypt"

	"go-demo/internal/domain"
	"go-demo/internal/httpx"
)

const (
	sessionUserID   = "user_id"
	sessionUsername = "username"

	maxLoginFormSize = 4 << 10
)

const dummyHash = "$2a$10$/isY34asNF7m6SQ2DHfHYeWeckxvXScbgtGoXo2CAJqpiAFDAXyl2"

func NewSessionManager(store scs.Store, idleTimeout time.Duration, secureCookie bool) *scs.SessionManager {
	sessions := scs.New()
	sessions.Store = store
	sessions.HashTokenInStore = true
	sessions.IdleTimeout = idleTimeout
	sessions.Lifetime = 24 * time.Hour
	sessions.Cookie.Name = "session"
	sessions.Cookie.HttpOnly = true
	sessions.Cookie.Secure = secureCookie
	sessions.Cookie.SameSite = http.SameSiteLaxMode
	sessions.ErrorFunc = httpx.WriteError

	return sessions
}

type userRepository interface {
	GetByUsername(ctx context.Context, username string) (domain.User, error)
}

type AuthService struct {
	users userRepository
}

func NewAuthService(users userRepository) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) Authenticate(ctx context.Context, username, password string) (domain.User, error) {
	user, err := s.users.GetByUsername(ctx, username)
	if errors.Is(err, domain.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(password))
		return domain.User{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return domain.User{}, domain.ErrInvalidCredentials
	}

	return user, nil
}

type userKey struct{}

type sessionUser struct {
	ID       int
	Username string
}

func currentUser(ctx context.Context) sessionUser {
	user, ok := ctx.Value(userKey{}).(sessionUser)
	if !ok {
		panic("userapi: handler is not protected with requireUser")
	}
	return user
}

type authHandler struct {
	service  *AuthService
	sessions *scs.SessionManager
}

func (h *authHandler) requireUser(next, anonymous http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := sessionUser{
			ID:       h.sessions.GetInt(r.Context(), sessionUserID),
			Username: h.sessions.GetString(r.Context(), sessionUsername),
		}
		if user.ID == 0 {
			anonymous.ServeHTTP(w, r)
			return
		}

		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

func (h *authHandler) loginPage(w http.ResponseWriter, r *http.Request) error {
	return renderPage(w, http.StatusOK, "login.html", nil)
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginFormSize)
	if err := r.ParseForm(); err != nil {
		return &httpx.Error{Status: http.StatusBadRequest, Message: "Invalid form"}
	}

	user, err := h.service.Authenticate(r.Context(), r.PostForm.Get("username"), r.PostForm.Get("password"))
	if errors.Is(err, domain.ErrInvalidCredentials) {
		slog.WarnContext(r.Context(), "login failed")
		return renderPage(w, http.StatusUnauthorized, "login.html", "Invalid username or password")
	}
	if err != nil {
		return err
	}

	if err := h.sessions.RenewToken(r.Context()); err != nil {
		return err
	}
	h.sessions.Put(r.Context(), sessionUserID, user.ID)
	h.sessions.Put(r.Context(), sessionUsername, user.Username)

	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}

func (h *authHandler) logout(w http.ResponseWriter, r *http.Request) error {
	if err := h.sessions.Destroy(r.Context()); err != nil {
		return err
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
	return nil
}
