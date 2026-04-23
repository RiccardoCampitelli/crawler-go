package htmlparser_test

import (
	"crawler-main-go/htmlparser"
	"testing"
)

func TestParseLinks_BasicLinks(t *testing.T) {
	html := `<html><body>
		<a href="https://example.com">Link 1</a>
		<a href="/about">Link 2</a>
	</body></html>`

	links := htmlparser.ParseLinks(html)

	if len(links) != 2 {
		t.Fatalf("expected 2 links, got %d", len(links))
	}
	if links[0] != "https://example.com" {
		t.Errorf("expected %q, got %q", "https://example.com", links[0])
	}
	if links[1] != "/about" {
		t.Errorf("expected %q, got %q", "/about", links[1])
	}
}

func TestParseLinks_EmptyHref(t *testing.T) {
	html := `<html><body>
		<a href="">empty</a>
		<a href="https://example.com">valid</a>
	</body></html>`

	links := htmlparser.ParseLinks(html)

	if len(links) != 1 {
		t.Fatalf("expected 1 link (empty href filtered), got %d", len(links))
	}
	if links[0] != "https://example.com" {
		t.Errorf("expected %q, got %q", "https://example.com", links[0])
	}
}

func TestParseLinks_NoLinks(t *testing.T) {
	html := `<html><body><p>No links here</p></body></html>`

	links := htmlparser.ParseLinks(html)

	if len(links) != 0 {
		t.Errorf("expected 0 links, got %d", len(links))
	}
}

func TestParseLinks_AnchorWithoutHref(t *testing.T) {
	html := `<html><body>
		<a name="section">anchor without href</a>
		<a href="/page">link with href</a>
	</body></html>`

	links := htmlparser.ParseLinks(html)

	if len(links) != 1 {
		t.Fatalf("expected 1 link, got %d", len(links))
	}
	if links[0] != "/page" {
		t.Errorf("expected %q, got %q", "/page", links[0])
	}
}

func TestParseLinks_NestedLinks(t *testing.T) {
	html := `<html><body>
		<nav>
			<ul>
				<li><a href="/home">Home</a></li>
				<li><a href="/about">About</a></li>
			</ul>
		</nav>
	</body></html>`

	links := htmlparser.ParseLinks(html)

	if len(links) != 2 {
		t.Fatalf("expected 2 links, got %d", len(links))
	}
}

func TestParseLinks_InvalidHTML(t *testing.T) {
	// golang.org/x/net/html is lenient; test with truly broken input
	links := htmlparser.ParseLinks("")

	if links == nil {
		t.Error("expected non-nil slice for empty input")
	}
}

func TestParseLinks_RelativeAndAbsoluteLinks(t *testing.T) {
	html := `<html><body>
		<a href="https://example.com/page">absolute</a>
		<a href="/relative">relative</a>
		<a href="relative/path">relative no slash</a>
		<a href="#fragment">fragment only</a>
	</body></html>`

	links := htmlparser.ParseLinks(html)

	if len(links) != 4 {
		t.Fatalf("expected 4 links, got %d", len(links))
	}
}
