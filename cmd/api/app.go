package main

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ndemco/fantasy-draft-assistant/internal/auth"
	"github.com/ndemco/fantasy-draft-assistant/internal/config"
	"github.com/ndemco/fantasy-draft-assistant/internal/store"
)

// App holds the wired-up dependencies for the API binary.
type App struct {
	Router *gin.Engine
	Pool   *pgxpool.Pool
}

// NewApp builds the dependency graph for the API: a database pool, the
// stores and services built on top of it, and the HTTP router.
func NewApp(ctx context.Context, cfg config.Config) (*App, error) {
	pool, err := store.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}

	accountStore := store.NewAccountStore(pool)
	sessionStore := store.NewSessionStore(pool)
	authService := auth.NewService(accountStore, sessionStore, cfg.IsProduction())

	p, err := loadPages("web/templates", "signup", "home")
	if err != nil {
		return nil, err
	}

	router := newRouter(authService, p)

	return &App{Router: router, Pool: pool}, nil
}

func (a *App) Close() {
	a.Pool.Close()
}
