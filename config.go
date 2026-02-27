package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type TLSConfig struct {
	Domain   string `yaml:"domain"`
	Email    string `yaml:"email"`
	CacheDir string `yaml:"cache_dir"`
}

type Config struct {
	ListenHTTP  string   `yaml:"listen_http"`
	ListenHTTPS string   `yaml:"listen_https"`
	TLS         TLSConfig `yaml:"tls"`
	APIKeys     []string `yaml:"api_keys"`
	LogLevel    string   `yaml:"log_level"`
}

func LoadConfig(path string) (*Config, error) {
	cfg := &Config{
		ListenHTTP:  ":8080",
		ListenHTTPS: ":8443",
		LogLevel:    "info",
		TLS: TLSConfig{
			CacheDir: "certs",
		},
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	} else {
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("parsing config: %w", err)
		}
	}

	applyEnvOverrides(cfg)

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("MPROXY_API_KEYS"); v != "" {
		cfg.APIKeys = strings.Split(v, ",")
	}
	if v := os.Getenv("MPROXY_LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	if v := os.Getenv("MPROXY_LISTEN_HTTP"); v != "" {
		cfg.ListenHTTP = v
	}
	if v := os.Getenv("MPROXY_LISTEN_HTTPS"); v != "" {
		cfg.ListenHTTPS = v
	}
	if v := os.Getenv("MPROXY_TLS_DOMAIN"); v != "" {
		cfg.TLS.Domain = v
	}
	if v := os.Getenv("MPROXY_TLS_EMAIL"); v != "" {
		cfg.TLS.Email = v
	}
	if v := os.Getenv("MPROXY_TLS_CACHE_DIR"); v != "" {
		cfg.TLS.CacheDir = v
	}
}

func (c *Config) TLSEnabled() bool {
	return c.TLS.Domain != "" && c.TLS.Email != ""
}

func (c *Config) validate() error {
	if c.TLSEnabled() && c.TLS.CacheDir == "" {
		return fmt.Errorf("tls.cache_dir is required when tls is enabled")
	}
	return nil
}

func (c *Config) APIKeySet() map[string]struct{} {
	m := make(map[string]struct{}, len(c.APIKeys))
	for _, k := range c.APIKeys {
		k = strings.TrimSpace(k)
		if k != "" {
			m[k] = struct{}{}
		}
	}
	return m
}
