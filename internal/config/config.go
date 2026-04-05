package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const DefaultBaseURL = "https://proxy.distil.net"

type FileConfig struct {
	APIKey  string `json:"api_key"`
	BaseURL string `json:"base_url"`
}

type ResolveOptions struct {
	ExplicitAPIKey string
	ExplicitBase   string
	ConfigPath     string
	EnvLookup      func(string) string
	HomeDir        func() (string, error)
}

type Resolved struct {
	APIKey     string
	BaseURL    string
	ConfigPath string
}

func Resolve(opts ResolveOptions) (Resolved, error) {
	envLookup := opts.EnvLookup
	if envLookup == nil {
		envLookup = os.Getenv
	}

	homeDir := opts.HomeDir
	if homeDir == nil {
		homeDir = os.UserHomeDir
	}

	cfgPath := opts.ConfigPath
	if cfgPath == "" {
		home, err := homeDir()
		if err != nil {
			return Resolved{}, fmt.Errorf("resolve home directory: %w", err)
		}
		cfgPath = filepath.Join(home, ".distil", "config.json")
	}

	fileCfg, err := Load(cfgPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Resolved{}, err
	}

	apiKey := firstNonBlank(opts.ExplicitAPIKey, envLookup("DISTIL_API_KEY"), fileCfg.APIKey)
	if apiKey == "" {
		return Resolved{}, fmt.Errorf("missing API key; set DISTIL_API_KEY or write %s", cfgPath)
	}

	baseURL := firstNonBlank(opts.ExplicitBase, envLookup("DISTIL_BASE_URL"), fileCfg.BaseURL, DefaultBaseURL)

	return Resolved{
		APIKey:     apiKey,
		BaseURL:    strings.TrimRight(baseURL, "/"),
		ConfigPath: cfgPath,
	}, nil
}

func Load(path string) (FileConfig, error) {
	payload, err := os.ReadFile(path)
	if err != nil {
		return FileConfig{}, err
	}

	var cfg FileConfig
	if err := json.Unmarshal(payload, &cfg); err != nil {
		return FileConfig{}, fmt.Errorf("parse config %s: %w", path, err)
	}

	return cfg, nil
}

func firstNonBlank(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
