package config

import (
	"encoding/json"
	"errors"
	"os"
)

type Config struct {
	AppName       string `json:"app_name"`
	DNSAddress    string `json:"dns_address"`
	WebAddress    string `json:"web_address"`
	DataDirectory string `json:"data_directory"`
	LogLevel      string `json:"log_level"`
}

func Default() Config {
	return Config{
		AppName:       "IZR Gate",
		DNSAddress:    "0.0.0.0:5353",
		WebAddress:    "127.0.0.1:8080",
		DataDirectory: "./data",
		LogLevel:      "info",
	}
}

func Load(path string) (Config, error) {
	cfg := Default()

	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return Config{}, err
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func Save(path string, cfg Config) error {
	if err := os.MkdirAll(directory(path), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}

func directory(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			if i == 0 {
				return path[:1]
			}
			return path[:i]
		}
	}
	return "."
}
