package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Config struct {
	AppName       string `json:"app_name"`
	DNSAddress    string `json:"dns_address"`
	UpstreamDNS   string `json:"upstream_dns"`
	WebAddress    string `json:"web_address"`
	DataDirectory string `json:"data_directory"`
	LogLevel      string `json:"log_level"`
}

func Default() Config {
	return Config{
		AppName:       "IZR Gate Community",
		DNSAddress:    "127.0.0.1:5353",
		UpstreamDNS:   "1.1.1.1:53",
		WebAddress:    "127.0.0.1:8080",
		DataDirectory: "./data",
		LogLevel:      "info",
	}
}

func Load(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return Config{}, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}

	if cfg.DNSAddress == "" || cfg.UpstreamDNS == "" ||
		cfg.WebAddress == "" || cfg.DataDirectory == "" {
		return Config{}, errors.New("required configuration value is empty")
	}

	return cfg, nil
}

func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0600)
}
