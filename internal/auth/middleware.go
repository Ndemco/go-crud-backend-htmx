package auth

import (
	"context"
	"net/http"

	"github.com/ndemco/go-crud-backend-htmx/internal/httpx"
	"github.com/ndemco/go-crud-backend-htmx/internal/store"
)

// accountContextKey keys the authenticated account on the request context. It
// is an unexported struct type so no other package can collide with it.
type accountContextKey struct{}

// RequireAuth guards JSON API routes: an unauthenticated request gets a 401
// with an error body.
func (s *Service) RequireAuth(next http.Handler) http.Handler {
	return s.authenticate(next, func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
	})
}

// RequireAuthRedirect guards server-rendered page routes, sending
// unauthenticated requests to redirectTo instead of returning a JSON error —
// a browser navigating to a page should land somewhere it can act on.
func (s *Service) RequireAuthRedirect(redirectTo string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return s.authenticate(next, func(w http.ResponseWriter, r *http.Request) {
			// htmx doesn't treat a 302 the way a browser does: it would
			// follow it and swap the target page's body into the current
			// one. HX-Redirect tells htmx to navigate instead.
			if r.Header.Get("HX-Request") == "true" {
				w.Header().Set("HX-Redirect", redirectTo)
				w.WriteHeader(http.StatusNoContent)
				return
			}
			http.Redirect(w, r, redirectTo, http.StatusFound)
		})
	}
}

// authenticate resolves the session cookie and, on success, passes the
// account to next via the request context. It delegates failures to
// unauthorized so API and page routes can answer differently.
func (s *Service) authenticate(next http.Handler, unauthorized http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			unauthorized(w, r)
			return
		}

		account, err := s.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			unauthorized(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), accountContextKey{}, account)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// AccountFromContext returns the account RequireAuth stored on the context,
// or nil if the request didn't pass through an auth guard.
func AccountFromContext(ctx context.Context) *store.Account {
	account, _ := ctx.Value(accountContextKey{}).(*store.Account)
	return account
}
