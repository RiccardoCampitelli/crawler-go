package htmlparser

import (
	"strings"

	"golang.org/x/net/html"
)

// ParseLinks extracts all href values from anchor tags in the given HTML.
// Returns an empty slice if the HTML cannot be parsed or contains no links.
func ParseLinks(htmlContent string) []string {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return []string{}
	}

	links := []string{}
	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" && attr.Val != "" {
					links = append(links, attr.Val)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}
	traverse(doc)

	return links
}
