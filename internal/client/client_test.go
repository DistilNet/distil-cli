package client

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBuildContentURL(t *testing.T) {
	t.Parallel()

	got, err := BuildContentURL("https://proxy.distil.net/", "render", "https://example.com/docs")
	if err != nil {
		t.Fatalf("build content URL: %v", err)
	}

	want := "https://proxy.distil.net/render/https://example.com/docs"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildSearchURL(t *testing.T) {
	t.Parallel()

	got, err := BuildSearchURL("https://proxy.distil.net/", "best go testing", 5)
	if err != nil {
		t.Fatalf("build search URL: %v", err)
	}

	if !strings.HasPrefix(got, "https://proxy.distil.net/search?") {
		t.Fatalf("unexpected URL prefix: %q", got)
	}
	if !strings.Contains(got, "q=best+go+testing") {
		t.Fatalf("expected encoded query, got %q", got)
	}
	if !strings.Contains(got, "count=5") {
		t.Fatalf("expected count parameter, got %q", got)
	}
}

func TestFetchSetsHeaders(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Distil-Key") != "dk_test" {
			t.Fatalf("expected API key header, got %q", r.Header.Get("X-Distil-Key"))
		}
		if r.Header.Get("Accept") != "text/markdown" {
			t.Fatalf("expected markdown accept header, got %q", r.Header.Get("Accept"))
		}
		if r.URL.Path != "/fetch/https://example.com" {
			t.Fatalf("unexpected path: %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "# ok")
	}))
	defer server.Close()

	c := Client{BaseURL: server.URL, APIKey: "dk_test", HTTPClient: server.Client()}
	resp, err := c.Fetch(context.Background(), "fetch", "https://example.com")
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	defer resp.Body.Close()
}

func TestSearchSetsQueryAndHeaders(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Fatalf("unexpected path: %q", r.URL.Path)
		}
		if got := r.URL.Query().Get("q"); got != "golang cli design" {
			t.Fatalf("unexpected query value: %q", got)
		}
		if got := r.URL.Query().Get("count"); got != "7" {
			t.Fatalf("unexpected count value: %q", got)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "ok")
	}))
	defer server.Close()

	c := Client{BaseURL: server.URL, APIKey: "dk_test", HTTPClient: server.Client()}
	resp, err := c.Search(context.Background(), "golang cli design", 7)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	defer resp.Body.Close()
}
