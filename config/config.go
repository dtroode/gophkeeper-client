package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Config contains client configuration parameters.
type Config struct {
	LogLevel     int    `env:"LOG_LEVEL"`
	ServerAddr   string `env:"SERVER_ADDR"`
	ServerUseSSL bool   `env:"SERVER_USE_SSL"`
	ShowVersion  bool   `env:"GOPHKEEPER_VERSION"`
}

func (c *Config) setDefaults() {
	c.LogLevel = 0
	c.ServerAddr = "localhost:50051"
	c.ServerUseSSL = false
	c.ShowVersion = false
}

// Initialize creates and initializes client configuration.
// It loads defaults and applies environment variables.
//
// Returns a fully configured Config instance or an error if parsing fails.
func Initialize() (*Config, error) {
	config := &Config{}
	config.setDefaults()

	if err := env.Parse(config); err != nil {
		return nil, fmt.Errorf("failed to parse environment variables: %w", err)
	}

	return config, nil
}

// Print prints a human-readable configuration summary to stdout.
func (c *Config) Print() {
	fmt.Printf(`GophKeeper Client Configuration:
Server Address: %s
Use SSL: %t
Log Level: %d
`, c.ServerAddr, c.ServerUseSSL, c.LogLevel)
}
