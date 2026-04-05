package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunHelp(t *testing.T) {
	t.Parallel()

	var stdout bytes.Buffer
	app := &App{Stdout: &stdout, Stderr: &bytes.Buffer{}}

	if code := app.Run([]string{"help"}); code != 0 {
		t.Fatalf("expected success, got %d", code)
	}
	if !strings.Contains(stdout.String(), "fetch <url>") {
		t.Fatalf("expected help output, got %q", stdout.String())
	}
}

func TestFetchWritesResponseToStdout(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/fetch/https://example.com" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte("hello world"))
	}))
	defer server.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	app := &App{
		Stdout:     &stdout,
		Stderr:     &stderr,
		HTTPClient: server.Client(),
		EnvLookup: func(key string) string {
			switch key {
			case "DISTIL_API_KEY":
				return "dk_test"
			case "DISTIL_BASE_URL":
				return server.URL
			default:
				return ""
			}
		},
	}

	if code := app.Run([]string{"fetch", "https://example.com"}); code != 0 {
		t.Fatalf("expected success, got %d stderr=%q", code, stderr.String())
	}
	if stdout.String() != "hello world" {
		t.Fatalf("unexpected stdout %q", stdout.String())
	}
}

func TestSearchWritesResponseToFile(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		_, _ = w.Write([]byte("result payload"))
	}))
	defer server.Close()

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	outPath := filepath.Join(t.TempDir(), "out.md")
	app := &App{
		Stdout:     &stdout,
		Stderr:     &stderr,
		HTTPClient: server.Client(),
		EnvLookup: func(key string) string {
			switch key {
			case "DISTIL_API_KEY":
				return "dk_test"
			case "DISTIL_BASE_URL":
				return server.URL
			default:
				return ""
			}
		},
	}

	if code := app.Run([]string{"search", "--count", "3", "-o", outPath, "golang", "testing"}); code != 0 {
		t.Fatalf("expected success, got %d stderr=%q", code, stderr.String())
	}

	payload, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output file: %v", err)
	}
	if string(payload) != "result payload" {
		t.Fatalf("unexpected file payload %q", string(payload))
	}
}

func TestMissingAPIKeyFails(t *testing.T) {
	t.Parallel()

	var stderr bytes.Buffer
	app := &App{
		Stdout:    &bytes.Buffer{},
		Stderr:    &stderr,
		EnvLookup: func(string) string { return "" },
		HomeDir: func() (string, error) {
			return t.TempDir(), nil
		},
	}

	if code := app.Run([]string{"fetch", "https://example.com"}); code == 0 {
		t.Fatal("expected failure")
	}
	if !strings.Contains(stderr.String(), "missing API key") {
		t.Fatalf("unexpected stderr %q", stderr.String())
	}
}
