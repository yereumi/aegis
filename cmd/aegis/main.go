package main

import (
	"fmt"
	"os"

	"github.com/aegisops/aegis/internal/app/config"
)

func main() {
	cfg := config.Load()

	command := "help"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	switch command {
	case "doctor":
		runDoctor(cfg)
	case "serve":
		fmt.Println("run `aegis-api` to start the API server and `aegis-worker` to start the worker")
	case "config":
		fmt.Println("config bootstrap is not implemented yet")
	default:
		printHelp()
	}
}

func runDoctor(cfg config.Config) {
	fmt.Printf("app=%s env=%s\n", cfg.App.Name, cfg.App.Environment)
	fmt.Printf("http_addr=%s\n", cfg.HTTP.ListenAddr)
	fmt.Printf("llm_base_url=%s\n", cfg.LLM.BaseURL)

	if cfg.Slack.WebhookURL == "" {
		fmt.Println("slack_webhook=missing")
	} else {
		fmt.Println("slack_webhook=configured")
	}
}

func printHelp() {
	fmt.Println("aegis commands:")
	fmt.Println("  doctor   validate effective runtime configuration")
	fmt.Println("  serve    print control-plane startup guidance")
	fmt.Println("  config   bootstrap local config (planned)")
}
