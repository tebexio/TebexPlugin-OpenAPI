package tebex_go_test

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config is the live test configuration (e2e_config.json, git-ignored).
type Config struct {
	// Secret is the game server's secret key, sent as X-Tebex-Secret.
	Secret string `json:"secret"`
	// BaseURL overrides the SDK's server URL (e.g. https://plugin.dev.tebex.io).
	BaseURL string `json:"baseUrl"`
	// Variables are path/body substitutions (packageId, transactionId, ...).
	// All values are strings; numeric SDK params are converted at call time.
	Variables map[string]string `json:"variables"`
	// Order is the sequence of operationIds to exercise, in run order.
	Order []string `json:"order"`
}

func loadConfig(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if c.Variables == nil {
		c.Variables = map[string]string{}
	}
	return &c, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
