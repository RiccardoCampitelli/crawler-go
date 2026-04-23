package crawler_test

import (
	"crawler-main-go/config"
	"crawler-main-go/crawler"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
)

func TestCrawler_SinglePage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<html><body><p>No links</p></body></html>")
	}))
	defer server.Close()

	cfg := config.Config{
		BaseURL:           server.URL,
		DomainRestriction: "127.0.0.1",
		Depth:             1,
	}
	c := crawler.New(cfg)
	urls, err := c.Start()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(urls) != 1 {
		t.Errorf("expected 1 URL (base only), got %d: %v", len(urls), urls)
	}
}

func TestCrawler_FollowsLinks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, `<html><body>
				<a href="/about">About</a>
				<a href="/contact">Contact</a>
			</body></html>`)
		default:
			fmt.Fprint(w, "<html><body><p>leaf page</p></body></html>")
		}
	}))
	defer server.Close()

	cfg := config.Config{
		BaseURL:           server.URL + "/",
		DomainRestriction: "127.0.0.1",
		Depth:             1,
	}
	c := crawler.New(cfg)
	urls, err := c.Start()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should have base + /about + /contact
	if len(urls) != 3 {
		t.Errorf("expected 3 URLs, got %d: %v", len(urls), urls)
	}
}

func TestCrawler_RespectsDepthLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, `<html><body><a href="/level1">level1</a></body></html>`)
		case "/level1":
			fmt.Fprint(w, `<html><body><a href="/level2">level2</a></body></html>`)
		case "/level2":
			fmt.Fprint(w, `<html><body><a href="/level3">level3</a></body></html>`)
		default:
			fmt.Fprint(w, "<html><body><p>deep page</p></body></html>")
		}
	}))
	defer server.Close()

	cfg := config.Config{
		BaseURL:           server.URL + "/",
		DomainRestriction: "127.0.0.1",
		Depth:             1,
	}
	c := crawler.New(cfg)
	urls, err := c.Start()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	sort.Strings(urls)
	// depth=1: crawls / (depth 0) and /level1 (depth 1), but not /level2
	if len(urls) != 2 {
		t.Errorf("expected 2 URLs with depth=1, got %d: %v", len(urls), urls)
	}
}

func TestCrawler_DeduplicatesURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Both pages link to each other
		switch r.URL.Path {
		case "/page1":
			fmt.Fprint(w, `<html><body>
				<a href="/page1">self</a>
				<a href="/page2">page2</a>
			</body></html>`)
		case "/page2":
			fmt.Fprint(w, `<html><body>
				<a href="/page1">page1</a>
				<a href="/page2">self</a>
			</body></html>`)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		BaseURL:           server.URL + "/page1",
		DomainRestriction: "127.0.0.1",
		Depth:             2,
	}
	c := crawler.New(cfg)
	urls, err := c.Start()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(urls) != 2 {
		t.Errorf("expected 2 unique URLs, got %d: %v", len(urls), urls)
	}
}

func TestCrawler_FiltersDomainRestriction(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body>
			<a href="/internal">internal</a>
			<a href="https://external.com/page">external</a>
		</body></html>`)
	}))
	defer server.Close()

	cfg := config.Config{
		BaseURL:           server.URL,
		DomainRestriction: "127.0.0.1",
		Depth:             1,
	}
	c := crawler.New(cfg)
	urls, err := c.Start()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should have base URL + /internal, but not external.com
	if len(urls) != 2 {
		t.Errorf("expected 2 URLs (external filtered), got %d: %v", len(urls), urls)
	}
}

func TestCrawler_HandlesFailedFetches(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			fmt.Fprint(w, `<html><body>
				<a href="/ok">ok</a>
				<a href="/broken">broken</a>
			</body></html>`)
		case "/ok":
			fmt.Fprint(w, "<html><body>ok</body></html>")
		case "/broken":
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	cfg := config.Config{
		BaseURL:           server.URL + "/",
		DomainRestriction: "127.0.0.1",
		Depth:             1,
	}
	c := crawler.New(cfg)
	urls, err := c.Start()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Base + /ok + /broken (broken is visited but failed)
	if len(urls) != 3 {
		t.Errorf("expected 3 URLs, got %d: %v", len(urls), urls)
	}
}

func TestCrawler_DepthZero(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body><a href="/page">page</a></body></html>`)
	}))
	defer server.Close()

	cfg := config.Config{
		BaseURL:           server.URL,
		DomainRestriction: "127.0.0.1",
		Depth:             0,
	}
	c := crawler.New(cfg)
	urls, err := c.Start()

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Depth 0: fetches base URL but does not follow any links
	if len(urls) != 1 {
		t.Errorf("expected 1 URL with depth=0, got %d: %v", len(urls), urls)
	}
}
