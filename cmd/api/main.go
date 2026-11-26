package main

import (
	"context"
	"log"

	"github.com/ndemco/fantasy-draft-assistant/internal/config"
)

func main() {
	cfg := config.Load()

	app, err := NewApp(context.Background(), cfg)
	if err != nil {
		log.Fatalf("failed to build app: %v", err)
	}
	defer app.Close()

	app.Router.Run(":" + cfg.Port)
}
