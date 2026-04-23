package urlparser

import (
	"net/url"
	"strings"
)

// ParseURLs normalizes and validates multiple raw URLs against the given base URL
// and domain restriction. Only URLs matching the domain restriction are returned.
func ParseURLs(rawURLs []string, baseURL string, domainRestriction string) []string {
	base, err := url.Parse(baseURL)
	if err != nil {
		return nil
	}

	var result []string
	for _, rawURL := range rawURLs {
		if parsed, ok := parseURL(rawURL, base, domainRestriction); ok {
			result = append(result, parsed)
		}
	}
	return result
}

// parseURL resolves, validates, and normalizes a single raw URL.
// Returns the normalized URL and true if valid; empty string and false otherwise.
func parseURL(rawURL string, base *url.URL, domainRestriction string) (string, bool) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", false
	}

	// Resolve relative URLs against the base
	resolved := base.ResolveReference(u)

	// Only allow http and https schemes
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", false
	}

	// Enforce exact hostname match (no subdomains)
	if resolved.Hostname() != domainRestriction {
		return "", false
	}

	// Strip URL fragment
	resolved.Fragment = ""

	// Remove trailing slash from path for consistency
	resolved.Path = strings.TrimRight(resolved.Path, "/")

	return resolved.String(), true
}
