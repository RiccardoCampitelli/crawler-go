package crawler

import (
	"crawler-main-go/config"
	"crawler-main-go/htmlparser"
	"crawler-main-go/logger"
	"crawler-main-go/urlfetcher"
	"crawler-main-go/urlparser"
)

type Crawler struct {
	config  config.Config
	visited map[string]bool
}

func New(cfg config.Config) *Crawler {
	return &Crawler{
		config:  cfg,
		visited: make(map[string]bool),
	}
}

type queueItem struct {
	url   string
	depth int
}

func (c *Crawler) Start() ([]string, error) {
	c.visited = make(map[string]bool)
	c.visited[c.config.BaseURL] = true

	queue := []queueItem{{url: c.config.BaseURL, depth: 0}}

	for len(queue) > 0 {
		// Collect all items at the current depth level into a batch so they
		// can be fetched concurrently by the worker pool.
		currentDepth := queue[0].depth
		batchEnd := 0
		for batchEnd < len(queue) && queue[batchEnd].depth == currentDepth {
			batchEnd++
		}
		batch := queue[:batchEnd]
		queue = queue[batchEnd:]

		urls := make([]string, len(batch))
		for i, item := range batch {
			urls[i] = item.url
		}

		logger.Info("Crawling %d URL(s) at depth %d", len(urls), currentDepth)
		results := urlfetcher.FetchAll(urls, c.config.WorkerCount)

		if currentDepth >= c.config.Depth {
			for _, r := range results {
				if !r.Success {
					logger.Error("Failed to fetch: %s", r.URL)
				}
			}
			// this effectively exits the loop and stops the crawler
			// because the queue is empty
			continue
		}

		discovered := make(map[string]bool)
		for _, result := range results {
			if !result.Success {
				logger.Error("Failed to fetch: %s", result.URL)
				continue
			}

			rawLinks := htmlparser.ParseLinks(result.HTML)
			parsedURLs := urlparser.ParseURLs(rawLinks, result.URL, c.config.DomainRestriction)

			for _, url := range parsedURLs {
				if !c.visited[url] && !discovered[url] {
					discovered[url] = true
					c.visited[url] = true
					queue = append(queue, queueItem{url: url, depth: currentDepth + 1})
				}
			}
		}
	}

	result := make([]string, 0, len(c.visited))
	for url := range c.visited {
		result = append(result, url)
	}
	return result, nil
}
