package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/ndemco/fantasy-draft-assistant/internal/config"
)

func main() {
	cfg := config.Load()

	app, err := NewApp(context.Background(), cfg)
	if err != nil {
		log.Fatalf("failed to build app: %v", err)
	}
	defer app.Close()

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: app.Router,
	}

	log.Printf("listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}
