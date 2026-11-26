package auth

import (
	"errors"
	"html"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ndemco/fantasy-draft-assistant/internal/store"
)

type signUpRequest struct {
	Email    string `json:"email" form:"email" binding:"required,email"`
	Name     string `json:"name" form:"name" binding:"required"`
	Password string `json:"password" form:"password" binding:"required,min=8"`
}

func (s *Service) SignUpHandler(c *gin.Context) {
	var req signUpRequest
	if err := c.ShouldBind(&req); err != nil {
		s.respondSignUpError(c, http.StatusBadRequest, err.Error())
		return
	}

	account, token, expiresAt, err := s.SignUp(c.Request.Context(), req.Email, req.Name, req.Password)
	if err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			s.respondSignUpError(c, http.StatusConflict, "email already registered")
			return
		}
		s.respondSignUpError(c, http.StatusInternalServerError, "internal error")
		return
	}

	s.setSessionCookie(c, token, expiresAt)

	if c.GetHeader("HX-Request") == "true" {
		c.Header("HX-Redirect", "/home")
		c.Status(http.StatusCreated)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": account.ID, "email": account.Email, "name": account.Name})
}

// respondSignUpError reports a sign-up failure, rendering an HTML fragment
// for HTMX requests (so the form can swap it into an error slot) and JSON
// for everything else.
func (s *Service) respondSignUpError(c *gin.Context, status int, message string) {
	if c.GetHeader("HX-Request") == "true" {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.String(status, `<p class="form-error">%s</p>`, html.EscapeString(message))
		return
	}
	c.JSON(status, gin.H{"error": message})
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (s *Service) LoginHandler(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, expiresAt, err := s.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	s.setSessionCookie(c, token, expiresAt)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Service) LogoutHandler(c *gin.Context) {
	if token, err := c.Cookie(SessionCookieName); err == nil && token != "" {
		_ = s.Logout(c.Request.Context(), token)
	}
	s.clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (s *Service) MeHandler(c *gin.Context) {
	account := AccountFromContext(c)
	c.JSON(http.StatusOK, gin.H{"id": account.ID, "email": account.Email, "name": account.Name})
}

func (s *Service) setSessionCookie(c *gin.Context, token string, expiresAt time.Time) {
	maxAge := int(time.Until(expiresAt).Seconds())
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName, token, maxAge, "/", "", s.secureCookies, true)
}

func (s *Service) clearSessionCookie(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(SessionCookieName, "", -1, "/", "", s.secureCookies, true)
}
