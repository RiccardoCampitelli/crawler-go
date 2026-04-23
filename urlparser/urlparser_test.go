package urlparser_test

import (
	"crawler-main-go/urlparser"
	"testing"
)

const baseURL = "https://example.com"
const domain = "example.com"

func TestParseURLs_AbsoluteURL(t *testing.T) {
	result := urlparser.ParseURLs([]string{"https://example.com/about"}, baseURL, domain)

	if len(result) != 1 {
		t.Fatalf("expected 1 URL, got %d", len(result))
	}
	if result[0] != "https://example.com/about" {
		t.Errorf("expected %q, got %q", "https://example.com/about", result[0])
	}
}

func TestParseURLs_RelativeURL(t *testing.T) {
	result := urlparser.ParseURLs([]string{"/about"}, baseURL, domain)

	if len(result) != 1 {
		t.Fatalf("expected 1 URL, got %d", len(result))
	}
	if result[0] != "https://example.com/about" {
		t.Errorf("expected %q, got %q", "https://example.com/about", result[0])
	}
}

func TestParseURLs_TrailingSlashRemoved(t *testing.T) {
	result := urlparser.ParseURLs([]string{"https://example.com/about/"}, baseURL, domain)

	if len(result) != 1 {
		t.Fatalf("expected 1 URL, got %d", len(result))
	}
	if result[0] != "https://example.com/about" {
		t.Errorf("expected trailing slash removed, got %q", result[0])
	}
}

func TestParseURLs_FragmentStripped(t *testing.T) {
	result := urlparser.ParseURLs([]string{"https://example.com/page#section"}, baseURL, domain)

	if len(result) != 1 {
		t.Fatalf("expected 1 URL, got %d", len(result))
	}
	if result[0] != "https://example.com/page" {
		t.Errorf("expected fragment stripped, got %q", result[0])
	}
}

func TestParseURLs_ExternalDomainFiltered(t *testing.T) {
	result := urlparser.ParseURLs([]string{"https://other.com/page"}, baseURL, domain)

	if len(result) != 0 {
		t.Errorf("expected external domain to be filtered, got %v", result)
	}
}

func TestParseURLs_SubdomainFiltered(t *testing.T) {
	result := urlparser.ParseURLs([]string{"https://sub.example.com/page"}, baseURL, domain)

	if len(result) != 0 {
		t.Errorf("expected subdomain to be filtered, got %v", result)
	}
}

func TestParseURLs_NonHttpSchemeFiltered(t *testing.T) {
	urls := []string{
		"mailto:test@example.com",
		"javascript:void(0)",
		"tel:+1234567890",
	}
	result := urlparser.ParseURLs(urls, baseURL, domain)

	if len(result) != 0 {
		t.Errorf("expected non-http schemes to be filtered, got %v", result)
	}
}

func TestParseURLs_FragmentOnlyURL(t *testing.T) {
	// Fragment-only URL resolves to base URL with no fragment
	result := urlparser.ParseURLs([]string{"#section"}, baseURL, domain)

	// Should resolve to https://example.com (base without fragment)
	if len(result) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result))
	}
	if result[0] != "https://example.com" {
		t.Errorf("expected %q, got %q", "https://example.com", result[0])
	}
}

func TestParseURLs_MultipleURLs(t *testing.T) {
	urls := []string{
		"https://example.com/page1",
		"https://other.com/page",
		"/page2",
		"https://example.com/page3#anchor",
	}
	result := urlparser.ParseURLs(urls, baseURL, domain)

	if len(result) != 3 {
		t.Fatalf("expected 3 valid URLs, got %d: %v", len(result), result)
	}
}

func TestParseURLs_EmptyInput(t *testing.T) {
	result := urlparser.ParseURLs([]string{}, baseURL, domain)

	if len(result) != 0 {
		t.Errorf("expected 0 results, got %d", len(result))
	}
}

func TestParseURLs_InvalidBaseURL(t *testing.T) {
	result := urlparser.ParseURLs([]string{"/about"}, "://invalid", domain)

	if result != nil {
		t.Errorf("expected nil result for invalid base URL, got %v", result)
	}
}
