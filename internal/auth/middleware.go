package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ndemco/fantasy-draft-assistant/internal/store"
)

const accountContextKey = "auth.account"

func (s *Service) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(SessionCookieName)
		if err != nil || token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		account, err := s.Authenticate(c.Request.Context(), token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		c.Set(accountContextKey, account)
		c.Next()
	}
}

func AccountFromContext(c *gin.Context) *store.Account {
	account, _ := c.Value(accountContextKey).(*store.Account)
	return account
}
