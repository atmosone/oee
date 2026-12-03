package config

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
)

//go:embed default.json
var data []byte

type Config struct {
	Postgres    Postgres `json:"postgres"`
	Logger      Logger   `json:"logger"`
	Workstation Server   `json:"workstation"`
}

type Postgres struct {
	DSN string `json:"dsn"`
}

type Logger struct {
	Level slog.Level `json:"level"`
}

type Server struct {
	Dist string `json:"dist"`
	Base string `json:"base"`
	Port int    `json:"port"`
}

func Read(path string) (Config, error) {
	if path == "" {
		return defaultConfig()
	}
	return customConfig(path)
}

func defaultConfig() (Config, error) {
	const op = "config.defaultConfig"
	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("%s: %w", op, err)
	}
	return config, nil
}

func customConfig(path string) (Config, error) {
	const op = "config.customConfig"
	var config Config
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", op, err)
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf("%s: %w", op, err)
	}
	return config, nil
}
