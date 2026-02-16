package config

import (
	"errors"
	"go-service-template/internal/utils/env"

	"github.com/joho/godotenv"
)

var ErrMissingPort = errors.New("missing required config: SERVER_PORT")

// Config is the root configuration struct. It holds server settings and feature configs.
type Config struct {
	ServerPort int
}

// Load loads configuration from the environment. It loads the .env file first (via godotenv),
// then reads all config from the environment.
// Returns config and an error if required fields are missing.
func Load() (*Config, error) {
	_ = godotenv.Load(".env")

	port := env.Int("SERVER_PORT", 8080)
	if port == 0 {
		return nil, ErrMissingPort
	}

	return &Config{ServerPort: port}, nil
}
