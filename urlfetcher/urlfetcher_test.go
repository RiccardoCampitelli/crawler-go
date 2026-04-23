package urlfetcher_test

import (
	"crawler-main-go/urlfetcher"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestFetchAll_SuccessfulFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "<html><body><a href='/page'>link</a></body></html>")
	}))
	defer server.Close()

	results := urlfetcher.FetchAll([]string{server.URL}, 1)

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if !results[0].Success {
		t.Error("expected Success=true")
	}
	if results[0].URL != server.URL {
		t.Errorf("expected URL %q, got %q", server.URL, results[0].URL)
	}
	if results[0].HTML == "" {
		t.Error("expected non-empty HTML")
	}
}

func TestFetchAll_Non200Status(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	results := urlfetcher.FetchAll([]string{server.URL}, 1)

	if results[0].Success {
		t.Error("expected Success=false for 404 response")
	}
}

func TestFetchAll_NetworkError(t *testing.T) {
	results := urlfetcher.FetchAll([]string{"http://localhost:1"}, 1)

	if results[0].Success {
		t.Error("expected Success=false for unreachable host")
	}
}

func TestFetchAll_MultipleConcurrent(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		fmt.Fprintf(w, "<html><body>page %s</body></html>", r.URL.Path)
	}))
	defer server.Close()

	urls := []string{
		server.URL + "/page1",
		server.URL + "/page2",
		server.URL + "/page3",
	}

	results := urlfetcher.FetchAll(urls, 3)

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	for _, r := range results {
		if !r.Success {
			t.Errorf("expected Success=true for %q", r.URL)
		}
	}
}

func TestFetchAll_MixedSuccessAndFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			fmt.Fprint(w, "<html>ok</html>")
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer server.Close()

	results := urlfetcher.FetchAll([]string{server.URL + "/ok", server.URL + "/error"}, 2)

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	var okResult, errResult urlfetcher.Result
	for _, r := range results {
		if r.URL == server.URL+"/ok" {
			okResult = r
		} else {
			errResult = r
		}
	}

	if !okResult.Success {
		t.Error("expected /ok to succeed")
	}
	if errResult.Success {
		t.Error("expected /error to fail")
	}
}

func TestFetchAll_EmptyInput(t *testing.T) {
	results := urlfetcher.FetchAll([]string{}, 5)

	if len(results) != 0 {
		t.Errorf("expected 0 results, got %d", len(results))
	}
}

func TestFetchAll_RespectsWorkerCount(t *testing.T) {
	var mu sync.Mutex
	concurrent, peak := 0, 0

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		concurrent++
		if concurrent > peak {
			peak = concurrent
		}
		mu.Unlock()

		time.Sleep(50 * time.Millisecond)

		mu.Lock()
		concurrent--
		mu.Unlock()

		fmt.Fprint(w, "<html></html>")
	}))
	defer server.Close()

	urls := make([]string, 10)
	for i := range urls {
		urls[i] = fmt.Sprintf("%s/page%d", server.URL, i)
	}

	urlfetcher.FetchAll(urls, 3)

	if peak > 3 {
		t.Errorf("expected peak concurrency <= 3, got %d", peak)
	}
}
