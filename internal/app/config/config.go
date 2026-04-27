package config

import "os"

type Config struct {
	App   AppConfig
	HTTP  HTTPConfig
	LLM   LLMConfig
	Slack SlackConfig
}

type AppConfig struct {
	Name        string
	Environment string
}

type HTTPConfig struct {
	ListenAddr string
}

type LLMConfig struct {
	BaseURL string
	Model   string
}

type SlackConfig struct {
	WebhookURL string
}

func Load() Config {
	return Config{
		App: AppConfig{
			Name:        envOrDefault("AEGIS_APP_NAME", "aegis"),
			Environment: envOrDefault("AEGIS_ENV", "dev"),
		},
		HTTP: HTTPConfig{
			ListenAddr: envOrDefault("AEGIS_HTTP_ADDR", ":8080"),
		},
		LLM: LLMConfig{
			BaseURL: envOrDefault("AEGIS_LLM_BASE_URL", "http://localhost:8090"),
			Model:   envOrDefault("AEGIS_LLM_MODEL", "gpt-4.1-mini"),
		},
		Slack: SlackConfig{
			WebhookURL: os.Getenv("AEGIS_SLACK_WEBHOOK_URL"),
		},
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
