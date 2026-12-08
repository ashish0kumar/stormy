// config package to save city in toml file
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	City string `toml:"city"`
}

func LoadConfig() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("get homeDir: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "foggy")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}
	configPath := filepath.Join(configDir, "foggy.toml")

	file, err := os.OpenFile(configPath, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var cfg Config
	_, err = toml.NewDecoder(file).Decode(&cfg)
	if err != nil {
		return &Config{}, fmt.Errorf("decode config file: %w", err)
	}
	return &cfg, nil
}

func SaveConfig(city string) error {
	cfg := Config{
		City: city,
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("get homeDir: %w", err)
	}

	configDir := filepath.Join(homeDir, ".config", "foggy")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	configPath := filepath.Join(configDir, "foggy.toml")

	file, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	if err := toml.NewEncoder(file).Encode(cfg); err != nil {
		panic(fmt.Errorf("encode config file: %w", err))
	}

	return nil
}
