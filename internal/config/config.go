
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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
		return cfg, cfg.Validate()
	}
	if err != nil {
		return Config{}, fmt.Errorf("read configuration: %w", err)
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse configuration: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.AppName) == "" {
		return errors.New("app_name must not be empty")
	}

	if strings.TrimSpace(c.DataDirectory) == "" {
		return errors.New("data_directory must not be empty")
	}

	if err := validateHostPort(c.DNSAddress); err != nil {
		return fmt.Errorf("invalid dns_address: %w", err)
	}

	if err := validateHostPort(c.UpstreamDNS); err != nil {
		return fmt.Errorf("invalid upstream_dns: %w", err)
	}

	if err := validateHostPort(c.WebAddress); err != nil {
		return fmt.Errorf("invalid web_address: %w", err)
	}

	if !isLoopbackAddress(c.WebAddress) {
		return errors.New(
			"web_address must use localhost or a loopback IP address; remote dashboard access is not supported",
		)
	}

	return nil
}

func validateHostPort(address string) error {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("expected host:port format: %w", err)
	}

	if strings.TrimSpace(host) == "" {
		return errors.New("host must not be empty")
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return errors.New("port must be between 1 and 65535")
	}

	return nil
}

func isLoopbackAddress(address string) bool {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return false
	}

	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func Save(path string, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}

	directory := filepath.Dir(path)

	if err := os.MkdirAll(directory, 0700); err != nil {
		return fmt.Errorf("create configuration directory: %w", err)
	}

	file, err := os.CreateTemp(directory, ".izr-gate-config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary configuration: %w", err)
	}

	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0600); err != nil {
		_ = file.Close()
		return err
	}

	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace configuration: %w", err)
	}

	return nil
}
