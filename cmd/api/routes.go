package main

import (
	"net/http"

	"github.com/ndemco/go-crud-backend-htmx/internal/auth"
	"github.com/ndemco/go-crud-backend-htmx/internal/httpx"
)

func newRouter(authService *auth.Service, p pages) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// "GET /{$}" matches the root path and nothing else. A bare "GET /"
	// would act as a catch-all and swallow every unmatched request.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		p.render(w, http.StatusOK, "signup", nil)
	})

	mux.HandleFunc("POST /v1/signup", authService.SignUpHandler)
	mux.HandleFunc("POST /v1/login", authService.LoginHandler)
	mux.HandleFunc("POST /v1/logout", authService.LogoutHandler)

	mux.Handle("GET /v1/me", authService.RequireAuth(http.HandlerFunc(authService.MeHandler)))

	// Page routes redirect to the signup page when unauthenticated, rather
	// than returning the API's JSON 401.
	requirePage := authService.RequireAuthRedirect("/")
	mux.Handle("GET /home", requirePage(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			p.render(w, http.StatusOK, "home", auth.AccountFromContext(r.Context()))
		},
	)))

	return httpx.Chain(mux, httpx.Log, httpx.Recover)
}
