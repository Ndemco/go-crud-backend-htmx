package auth

import (
	"context"
	"net/http"

	"github.com/ndemco/fantasy-draft-assistant/internal/httpx"
	"github.com/ndemco/fantasy-draft-assistant/internal/store"
)

// accountContextKey keys the authenticated account on the request context. It
// is an unexported struct type so no other package can collide with it.
type accountContextKey struct{}

// RequireAuth rejects requests that don't carry a valid session cookie, and
// hands the authenticated account to the next handler via the request
// context.
func (s *Service) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			httpx.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		account, err := s.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			httpx.Error(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		ctx := context.WithValue(r.Context(), accountContextKey{}, account)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AccountFromContext returns the account RequireAuth stored on the context,
// or nil if the request didn't pass through RequireAuth.
func AccountFromContext(ctx context.Context) *store.Account {
	account, _ := ctx.Value(accountContextKey{}).(*store.Account)
	return account
}
