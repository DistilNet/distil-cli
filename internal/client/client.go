package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

func (c Client) Fetch(ctx context.Context, mode, targetURL string) (*http.Response, error) {
	requestURL, err := BuildContentURL(c.BaseURL, mode, targetURL)
	if err != nil {
		return nil, err
	}
	return c.do(ctx, requestURL, "text/markdown")
}

func (c Client) Screenshot(ctx context.Context, targetURL string) (*http.Response, error) {
	requestURL, err := BuildContentURL(c.BaseURL, "screenshot", targetURL)
	if err != nil {
		return nil, err
	}
	return c.do(ctx, requestURL, "")
}

func (c Client) Search(ctx context.Context, query string, count int) (*http.Response, error) {
	requestURL, err := BuildSearchURL(c.BaseURL, query, count)
	if err != nil {
		return nil, err
	}
	return c.do(ctx, requestURL, "text/markdown")
}

func BuildContentURL(baseURL, mode, targetURL string) (string, error) {
	if strings.TrimSpace(baseURL) == "" {
		return "", fmt.Errorf("base URL is required")
	}
	if err := validateTargetURL(targetURL); err != nil {
		return "", err
	}

	path := strings.TrimRight(baseURL, "/")
	if strings.TrimSpace(mode) != "" {
		path += "/" + strings.Trim(mode, "/")
	}
	path += "/" + strings.TrimSpace(targetURL)
	return path, nil
}

func BuildSearchURL(baseURL, query string, count int) (string, error) {
	if strings.TrimSpace(baseURL) == "" {
		return "", fmt.Errorf("base URL is required")
	}
	if strings.TrimSpace(query) == "" {
		return "", fmt.Errorf("query is required")
	}

	values := url.Values{}
	values.Set("q", strings.TrimSpace(query))
	if count > 0 {
		values.Set("count", fmt.Sprintf("%d", count))
	}

	return strings.TrimRight(baseURL, "/") + "/search?" + values.Encode(), nil
}

func (c Client) do(ctx context.Context, requestURL, accept string) (*http.Response, error) {
	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("X-Distil-Key", c.APIKey)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("perform request: %w", err)
	}
	return resp, nil
}

func validateTargetURL(targetURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(targetURL))
	if err != nil {
		return fmt.Errorf("invalid target URL: %w", err)
	}
	if parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("target URL must include scheme and host")
	}
	return nil
}
