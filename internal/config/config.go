package config

import (
	"fmt"

	"github.com/caarlos0/env"
	"github.com/joho/godotenv"
)

type Config struct {
	LLMApiKey  string `envconfig:"LLM_API_KEY" required"`
	LLMBaseURL string `envconfig:"LLM_BASE_URL" required"`
	LLMModel   string `envconfig:"LLM_MODEL" required"`
}

func Load() (*Config, error) {
	godotenv.Load()

	var config Config

	if err := env.Parse(&config); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

}
