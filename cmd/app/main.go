package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/pavel97go/users/internal/app"
	"github.com/pavel97go/users/internal/config"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()
	a, err := app.NewApp(cfg)
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}
	if err := a.Run(); err != nil {
		log.Fatalf("server stopped with error: %v", err)
	}
}
