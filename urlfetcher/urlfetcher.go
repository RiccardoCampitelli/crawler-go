package urlfetcher

import (
	"io"
	"net/http"
	"sync"
)

type Result struct {
	URL     string
	HTML    string
	Success bool
}

// FetchAll fetches all provided URLs concurrently using a bounded worker pool
// and returns their results. workerCount controls the maximum number of
// concurrent HTTP requests. Failed requests are returned with Success=false.
func FetchAll(urls []string, workerCount int) []Result {
	results := make([]Result, len(urls))
	if len(urls) == 0 {
		return results
	}

	if workerCount <= 0 {
		workerCount = 1
	}
	if workerCount > len(urls) {
		workerCount = len(urls)
	}

	type job struct {
		idx int
		url string
	}

	jobs := make(chan job, len(urls))
	for i, url := range urls {
		jobs <- job{i, url}
	}
	close(jobs)

	var wg sync.WaitGroup
	for range workerCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				results[j.idx] = fetch(j.url)
			}
		}()
	}

	wg.Wait()
	return results
}

func fetch(url string) Result {
	resp, err := http.Get(url) //nolint:gosec
	if err != nil {
		return Result{URL: url, Success: false}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Result{URL: url, Success: false}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Result{URL: url, Success: false}
	}

	return Result{URL: url, HTML: string(body), Success: true}
}
