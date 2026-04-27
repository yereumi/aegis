package main

import (
	"log"
	"time"

	"github.com/aegisops/aegis/internal/app/config"
)

func main() {
	cfg := config.Load()

	log.Printf("aegis-worker started in %s", cfg.App.Environment)

	// The real worker will consume incident jobs from a queue and drive
	// context, reasoning, policy, and execution asynchronously.
	for {
		time.Sleep(30 * time.Second)
	}
}
