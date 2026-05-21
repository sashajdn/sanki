package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const (
	DefaultAnkiConnectURL = "http://localhost:8765"
	DefaultDeck           = "llm-generated"
)

type Config struct {
	AnkiConnectURL string `yaml:"anki_connect_url"`
	DefaultDeck    string `yaml:"default_deck"`
}

func DefaultConfig() *Config {
	return &Config{
		AnkiConnectURL: DefaultAnkiConnectURL,
		DefaultDeck:    DefaultDeck,
	}
}

func configPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "sanki", "config.yaml"), nil
}

func Load() (*Config, error) {
	cfg := DefaultConfig()
	defer applyEnvOverrides(cfg)

	path, err := configPath()
	if err != nil {
		return cfg, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.AnkiConnectURL == "" {
		cfg.AnkiConnectURL = DefaultAnkiConnectURL
	}
	if cfg.DefaultDeck == "" {
		cfg.DefaultDeck = DefaultDeck
	}

	return cfg, nil
}

// applyEnvOverrides lets tests (and power users) override config values
// without writing to ~/.config. SANKI_ANKI_CONNECT_URL is the only one
// for now; add more here as needed.
func applyEnvOverrides(cfg *Config) {
	if urlOverride := os.Getenv("SANKI_ANKI_CONNECT_URL"); urlOverride != "" {
		cfg.AnkiConnectURL = urlOverride
	}
	if deckOverride := os.Getenv("SANKI_DEFAULT_DECK"); deckOverride != "" {
		cfg.DefaultDeck = deckOverride
	}
}

func (c *Config) Save() error {
	path, err := configPath()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
