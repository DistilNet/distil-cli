package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/exec-io/distil-cli/internal/client"
	"github.com/exec-io/distil-cli/internal/config"
	"github.com/exec-io/distil-cli/internal/version"
)

type App struct {
	Stdout     io.Writer
	Stderr     io.Writer
	HTTPClient *http.Client
	EnvLookup  func(string) string
	HomeDir    func() (string, error)
}

func New() *App {
	return &App{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}
}

func (a *App) Run(args []string) int {
	if len(args) == 0 {
		a.printHelp()
		return 0
	}

	switch args[0] {
	case "help", "--help", "-h":
		a.printHelp()
		return 0
	case "version":
		fmt.Fprintf(a.Stdout, "distil %s (%s, %s)\n", version.Version, version.Commit, version.Date)
		return 0
	case "fetch":
		return a.runContentCommand("fetch", args[1:])
	case "render":
		return a.runContentCommand("render", args[1:])
	case "raw":
		return a.runContentCommand("raw", args[1:])
	case "nocache":
		return a.runContentCommand("nocache", args[1:])
	case "screenshot":
		return a.runScreenshotCommand(args[1:])
	case "search":
		return a.runSearchCommand(args[1:])
	default:
		fmt.Fprintf(a.Stderr, "unknown command %q\n\n", args[0])
		a.printHelp()
		return 1
	}
}

func (a *App) runContentCommand(mode string, args []string) int {
	fs := newFlagSet(mode, a.Stderr)
	apiKey := fs.String("api-key", "", "Distil API key")
	baseURL := fs.String("base-url", "", "Distil proxy base URL")
	configPath := fs.String("config", "", "Path to distil config file")
	outputPath := fs.String("o", "", "Write output to a file instead of stdout")
	fs.StringVar(outputPath, "out", "", "Write output to a file instead of stdout")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintf(a.Stderr, "%s requires exactly one URL\n", mode)
		return 1
	}

	resolved, err := config.Resolve(config.ResolveOptions{
		ExplicitAPIKey: *apiKey,
		ExplicitBase:   *baseURL,
		ConfigPath:     *configPath,
		EnvLookup:      a.envLookup(),
		HomeDir:        a.homeDir(),
	})
	if err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}

	c := client.Client{
		BaseURL:    resolved.BaseURL,
		APIKey:     resolved.APIKey,
		HTTPClient: a.HTTPClient,
	}

	resp, err := c.Fetch(context.Background(), mode, rest[0])
	if err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}
	defer resp.Body.Close()

	if err := writeResponse(resp, *outputPath, a.Stdout); err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}

	return 0
}

func (a *App) runScreenshotCommand(args []string) int {
	fs := newFlagSet("screenshot", a.Stderr)
	apiKey := fs.String("api-key", "", "Distil API key")
	baseURL := fs.String("base-url", "", "Distil proxy base URL")
	configPath := fs.String("config", "", "Path to distil config file")
	outputPath := fs.String("o", "", "Write image output to a file instead of stdout")
	fs.StringVar(outputPath, "out", "", "Write image output to a file instead of stdout")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	rest := fs.Args()
	if len(rest) != 1 {
		fmt.Fprintln(a.Stderr, "screenshot requires exactly one URL")
		return 1
	}

	resolved, err := config.Resolve(config.ResolveOptions{
		ExplicitAPIKey: *apiKey,
		ExplicitBase:   *baseURL,
		ConfigPath:     *configPath,
		EnvLookup:      a.envLookup(),
		HomeDir:        a.homeDir(),
	})
	if err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}

	c := client.Client{
		BaseURL:    resolved.BaseURL,
		APIKey:     resolved.APIKey,
		HTTPClient: a.HTTPClient,
	}

	resp, err := c.Screenshot(context.Background(), rest[0])
	if err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}
	defer resp.Body.Close()

	if err := writeResponse(resp, *outputPath, a.Stdout); err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}

	return 0
}

func (a *App) runSearchCommand(args []string) int {
	fs := newFlagSet("search", a.Stderr)
	apiKey := fs.String("api-key", "", "Distil API key")
	baseURL := fs.String("base-url", "", "Distil proxy base URL")
	configPath := fs.String("config", "", "Path to distil config file")
	count := fs.Int("count", 10, "Maximum search results")
	outputPath := fs.String("o", "", "Write output to a file instead of stdout")
	fs.StringVar(outputPath, "out", "", "Write output to a file instead of stdout")

	if err := fs.Parse(args); err != nil {
		return 1
	}

	rest := fs.Args()
	if len(rest) == 0 {
		fmt.Fprintln(a.Stderr, "search requires a query")
		return 1
	}

	resolved, err := config.Resolve(config.ResolveOptions{
		ExplicitAPIKey: *apiKey,
		ExplicitBase:   *baseURL,
		ConfigPath:     *configPath,
		EnvLookup:      a.envLookup(),
		HomeDir:        a.homeDir(),
	})
	if err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}

	c := client.Client{
		BaseURL:    resolved.BaseURL,
		APIKey:     resolved.APIKey,
		HTTPClient: a.HTTPClient,
	}

	resp, err := c.Search(context.Background(), strings.Join(rest, " "), *count)
	if err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}
	defer resp.Body.Close()

	if err := writeResponse(resp, *outputPath, a.Stdout); err != nil {
		fmt.Fprintln(a.Stderr, err)
		return 1
	}

	return 0
}

func (a *App) printHelp() {
	fmt.Fprint(a.Stdout, helpText)
}

func (a *App) envLookup() func(string) string {
	if a.EnvLookup != nil {
		return a.EnvLookup
	}
	return os.Getenv
}

func (a *App) homeDir() func() (string, error) {
	if a.HomeDir != nil {
		return a.HomeDir
	}
	return os.UserHomeDir
}

func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	return fs
}

func writeResponse(resp *http.Response, outputPath string, stdout io.Writer) error {
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		message := strings.TrimSpace(string(payload))
		if message == "" {
			message = resp.Status
		}
		return fmt.Errorf("distil request failed: %s", message)
	}

	if outputPath != "" {
		file, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer func() { _ = file.Close() }()

		if _, err := io.Copy(file, resp.Body); err != nil {
			return fmt.Errorf("write output file: %w", err)
		}
		return nil
	}

	if _, err := io.Copy(stdout, resp.Body); err != nil {
		return fmt.Errorf("write stdout: %w", err)
	}
	return nil
}

var helpText = strings.TrimSpace(`
distil is the Distil content CLI.

Usage:
  distil <command> [options]

Commands:
  fetch <url>        Fetch a URL as clean Markdown
  render <url>       Render a JS-heavy URL before extracting Markdown
  raw <url>          Return the upstream response body
  nocache <url>      Bypass the Distil cache
  screenshot <url>   Capture a screenshot
  search <query>     Search the web through Distil
  version            Print the CLI version
  help               Show this help

Configuration:
  DISTIL_API_KEY     Distil API key
  DISTIL_BASE_URL    Override the proxy base URL
  ~/.distil/config.json

Example:
  distil fetch https://example.com
  distil search --count 5 best Go CLI patterns
`) + "\n"
