package auth

import (
	"errors"
	"fmt"
	"html"
	"net/http"
	"time"

	"github.com/ndemco/go-crud-backend-htmx/internal/httpx"
	"github.com/ndemco/go-crud-backend-htmx/internal/store"
)

type signUpRequest struct {
	Email    string `json:"email" form:"email" validate:"required,email"`
	Name     string `json:"name" form:"name" validate:"required"`
	Password string `json:"password" form:"password" validate:"required,min=8"`
}

func (s *Service) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	var req signUpRequest
	if err := httpx.Decode(r, &req); err != nil {
		s.respondSignUpError(w, r, http.StatusBadRequest, err.Error())
		return
	}

	account, token, expiresAt, err := s.SignUp(r.Context(), req.Email, req.Name, req.Password)
	if err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			s.respondSignUpError(w, r, http.StatusConflict, "email already registered")
			return
		}
		s.respondSignUpError(w, r, http.StatusInternalServerError, "internal error")
		return
	}

	s.setSessionCookie(w, token, expiresAt)

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/home")
		w.WriteHeader(http.StatusCreated)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, newAccountResponse(account))
}

// respondSignUpError reports a sign-up failure, rendering an HTML fragment
// for HTMX requests (so the form can swap it into an error slot) and JSON
// for everything else.
func (s *Service) respondSignUpError(w http.ResponseWriter, r *http.Request, status int, message string) {
	if r.Header.Get("HX-Request") == "true" {
		httpx.WriteHTML(w, status, fmt.Sprintf(`<p class="form-error">%s</p>`, html.EscapeString(message)))
		return
	}
	httpx.Error(w, status, message)
}

type loginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (s *Service) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	token, expiresAt, err := s.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	s.setSessionCookie(w, token, expiresAt)
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Service) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		_ = s.Logout(r.Context(), cookie.Value)
	}
	s.clearSessionCookie(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Service) MeHandler(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, newAccountResponse(AccountFromContext(r.Context())))
}

// accountResponse is the JSON shape our endpoints return for an account.
// It deliberately omits PasswordHash and the timestamps.
type accountResponse struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func newAccountResponse(account *store.Account) accountResponse {
	return accountResponse{ID: account.ID, Email: account.Email, Name: account.Name}
}

func (s *Service) setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, s.sessionCookie(token, int(time.Until(expiresAt).Seconds())))
}

func (s *Service) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, s.sessionCookie("", -1))
}

func (s *Service) sessionCookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     SessionCookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   s.secureCookies,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}
