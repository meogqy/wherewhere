package main

import (
	"log"

	"github.com/wherewhere/backend/internal/config"
	"github.com/wherewhere/backend/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if err := server.Run(cfg); err != nil {
		log.Fatalf("server: %v", err)
	}
}
