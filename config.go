package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config stores the currently selected schedule source.
type Config struct {
	Type  string `json:"type"` // "group" or "lecturer"
	ID    int    `json:"id"`
	Label string `json:"label"`
}

// configDir resolves the base config directory. It is a variable so tests can
// redirect it to a temporary directory.
var configDir = os.UserConfigDir

func configPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "rasp", "config.json"), nil
}

// LoadConfig reads the config file. A missing or empty config is not an
// error: it returns (nil, nil) so the caller can trigger the setup flow.
func LoadConfig() (*Config, error) {
	p, err := configPath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var c Config
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	if c.ID == 0 || c.Label == "" {
		return nil, nil
	}
	return &c, nil
}

// SaveConfig writes the config atomically enough for a single-user CLI.
func SaveConfig(c *Config) error {
	p, err := configPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o644)
}
