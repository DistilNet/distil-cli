package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolvePrefersExplicitValues(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"api_key":"dk_file","base_url":"https://file.example"}`), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Resolve(ResolveOptions{
		ExplicitAPIKey: "dk_flag",
		ExplicitBase:   "https://flag.example/",
		ConfigPath:     configPath,
		EnvLookup: func(key string) string {
			switch key {
			case "DISTIL_API_KEY":
				return "dk_env"
			case "DISTIL_BASE_URL":
				return "https://env.example"
			default:
				return ""
			}
		},
	})
	if err != nil {
		t.Fatalf("resolve config: %v", err)
	}

	if cfg.APIKey != "dk_flag" {
		t.Fatalf("expected explicit API key, got %q", cfg.APIKey)
	}
	if cfg.BaseURL != "https://flag.example" {
		t.Fatalf("expected trimmed explicit base URL, got %q", cfg.BaseURL)
	}
}

func TestResolveFallsBackToEnvThenFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"api_key":"dk_file","base_url":"https://file.example"}`), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Resolve(ResolveOptions{
		ConfigPath: configPath,
		EnvLookup: func(key string) string {
			switch key {
			case "DISTIL_API_KEY":
				return "dk_env"
			case "DISTIL_BASE_URL":
				return ""
			default:
				return ""
			}
		},
	})
	if err != nil {
		t.Fatalf("resolve config: %v", err)
	}

	if cfg.APIKey != "dk_env" {
		t.Fatalf("expected env API key, got %q", cfg.APIKey)
	}
	if cfg.BaseURL != "https://file.example" {
		t.Fatalf("expected file base URL, got %q", cfg.BaseURL)
	}
}

func TestResolveUsesDefaultsWhenConfigMissing(t *testing.T) {
	t.Parallel()

	cfg, err := Resolve(ResolveOptions{
		ConfigPath: filepath.Join(t.TempDir(), "missing.json"),
		EnvLookup: func(key string) string {
			if key == "DISTIL_API_KEY" {
				return "dk_env"
			}
			return ""
		},
	})
	if err != nil {
		t.Fatalf("resolve config: %v", err)
	}

	if cfg.BaseURL != DefaultBaseURL {
		t.Fatalf("expected default base URL, got %q", cfg.BaseURL)
	}
}

func TestResolveFailsWithoutAPIKey(t *testing.T) {
	t.Parallel()

	_, err := Resolve(ResolveOptions{
		ConfigPath: filepath.Join(t.TempDir(), "missing.json"),
		EnvLookup:  func(string) string { return "" },
	})
	if err == nil {
		t.Fatal("expected missing API key error")
	}
}
