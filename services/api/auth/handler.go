package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	// DefaultSessionTTL is an absolute (non-sliding) seven-day session.
	DefaultSessionTTL        = 7 * 24 * time.Hour
	defaultSessionCookieName = "p2l_session"
)

// Options controls cookie and session behaviour.
type Options struct {
	SessionTTL   time.Duration
	CookieSecure bool
	CookieName   string
}

// Handler serves /api/v1/auth/*.
type Handler struct {
	users    UserStore
	sessions SessionStore
	usage    UsageStore
	opts     Options
}

func NewHandler(users UserStore, sessions SessionStore, usage UsageStore, opts Options) *Handler {
	if opts.SessionTTL <= 0 {
		opts.SessionTTL = DefaultSessionTTL
	}
	if opts.CookieName == "" {
		opts.CookieName = defaultSessionCookieName
	}
	return &Handler{users: users, sessions: sessions, usage: usage, opts: opts}
}

// Routes returns the auth sub-router, mounted at /api/v1/auth.
func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Post("/register", h.Register)
	r.Post("/login", h.Login)
	r.Post("/logout", h.Logout)
	r.With(h.RequireUser).Get("/me", h.Me)
	return r
}

type userResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type meResponse struct {
	ID          string     `json:"id"`
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"`
	TokenUsage  TokenUsage `json:"token_usage"`
}

// Register creates a user and a session. Duplicate emails are a 409.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in registerRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "request body is invalid", map[string]string{"body": "must be a single valid JSON object"})
		return
	}
	in.Email = normalizeEmail(in.Email)
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if details := validateRegister(in); len(details) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "request validation failed", details)
		return
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		log.Printf("auth: hash password: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create account", nil)
		return
	}
	user, err := h.users.Create(r.Context(), in.Email, hash, in.DisplayName)
	if errors.Is(err, ErrEmailTaken) {
		writeError(w, http.StatusConflict, "email_taken", "email is already registered", nil)
		return
	}
	if err != nil {
		log.Printf("auth: create user: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create account", nil)
		return
	}

	h.rotateExistingSession(r)
	sessionID, err := h.sessions.Create(r.Context(), user.ID, h.opts.SessionTTL)
	if err != nil {
		log.Printf("auth: create session: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not create session", nil)
		return
	}
	h.setSessionCookie(w, sessionID)
	writeData(w, http.StatusCreated, toUserResponse(user))
}

// Login verifies credentials and rotates the session id.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in loginRequest
	if err := decodeJSON(r, &in); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "request body is invalid", map[string]string{"body": "must be a single valid JSON object"})
		return
	}
	in.Email = normalizeEmail(in.Email)
	if details := validateLogin(in); len(details) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "request validation failed", details)
		return
	}

	user, err := h.users.ByEmail(r.Context(), in.Email)
	if errors.Is(err, ErrUserNotFound) {
		// Burn the same Argon2id cost as a real check so timing does not
		// reveal whether the email exists.
		VerifyPassword(in.Password, dummyPasswordHash())
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect", nil)
		return
	}
	if err != nil {
		log.Printf("auth: load user by email: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not sign in", nil)
		return
	}
	if !VerifyPassword(in.Password, user.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect", nil)
		return
	}

	h.rotateExistingSession(r)
	sessionID, err := h.sessions.Create(r.Context(), user.ID, h.opts.SessionTTL)
	if err != nil {
		log.Printf("auth: create session: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not sign in", nil)
		return
	}
	h.setSessionCookie(w, sessionID)
	writeData(w, http.StatusOK, toUserResponse(user))
}

// Logout destroys the server-side session and clears the cookie. It is
// idempotent: a missing or already-expired session still returns 204.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	id := h.sessionID(r)
	h.clearSessionCookie(w)
	if id != "" {
		if err := h.sessions.Delete(r.Context(), id); err != nil {
			log.Printf("auth: delete session: %v", err)
			writeError(w, http.StatusInternalServerError, "internal_error", "could not sign out", nil)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

// Me returns the current user plus today's token usage summary.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID := UserIDFromContext(r.Context())
	user, err := h.users.ByID(r.Context(), userID)
	if errors.Is(err, ErrUserNotFound) {
		writeError(w, http.StatusUnauthorized, "unauthorized", "session is no longer valid", nil)
		return
	}
	if err != nil {
		log.Printf("auth: load current user: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not load account", nil)
		return
	}
	usage, err := h.usage.DailyTokens(r.Context(), user.ID)
	if err != nil {
		log.Printf("auth: load token usage: %v", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "could not load account", nil)
		return
	}
	writeData(w, http.StatusOK, meResponse{
		ID:          user.ID,
		Email:       user.Email,
		DisplayName: user.DisplayName,
		TokenUsage:  usage,
	})
}

type userIDContextKey struct{}

// UserIDFromContext returns the authenticated user id set by RequireUser.
func UserIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(userIDContextKey{}).(string)
	return id
}

// RequireUser resolves the session cookie to a user id and rejects anonymous
// requests with 401.
func (h *Handler) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := h.sessionID(r)
		if id == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
			return
		}
		userID, err := h.sessions.Get(r.Context(), id)
		if errors.Is(err, ErrSessionNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required", nil)
			return
		}
		if err != nil {
			log.Printf("auth: load session: %v", err)
			writeError(w, http.StatusInternalServerError, "internal_error", "could not verify session", nil)
			return
		}
		ctx := context.WithValue(r.Context(), userIDContextKey{}, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func toUserResponse(u User) userResponse {
	return userResponse{ID: u.ID, Email: u.Email, DisplayName: u.DisplayName}
}

func (h *Handler) sessionID(r *http.Request) string {
	cookie, err := r.Cookie(h.opts.CookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// rotateExistingSession deletes the session referenced by the incoming
// cookie so login/register never reuses a pre-authentication session id.
func (h *Handler) rotateExistingSession(r *http.Request) {
	if id := h.sessionID(r); id != "" {
		if err := h.sessions.Delete(r.Context(), id); err != nil {
			log.Printf("auth: delete rotated session: %v", err)
		}
	}
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, id string) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.opts.CookieName,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.opts.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(h.opts.SessionTTL / time.Second),
		Expires:  time.Now().Add(h.opts.SessionTTL),
	})
}

func (h *Handler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     h.opts.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.opts.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(1, 0),
	})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("body must contain a single JSON object")
	}
	return nil
}
