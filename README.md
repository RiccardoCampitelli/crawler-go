# Web Crawler

Hello! This is my basic implementation of a web crawler in Go

# Task

We'd like you to write a simple web crawler in a programming language you're familiar with. Given a starting URL, the crawler should visit each URL it finds on the same domain. It should print each URL visited, and a list of links found on that page. The crawler should be limited to one subdomain - so when you start with *https://monzo.com/*, it would crawl all pages on the monzo.com website, but not follow external links, for example to facebook.com or community.monzo.com.

We would like to see your own implementation of a web crawler. Please do not use frameworks like scrapy or go-colly which handle all the crawling behind the scenes or someone else's code. You are welcome to use libraries to handle things like HTML parsing.

## Prerequisites:

To be able to run this you will need to have the following installed:

- Go -> https://go.dev/doc/install

## Config

Have a look at `config/config.go`, there you can setup params
```go
func Default() Config {
    return Config{
        BaseURL:           "https://monzo.com",
        DomainRestriction: "monzo.com",
        Depth:             1,
        WorkerCount:       10,
    }
}
```

### BaseURL
This is the starting point of the crawler

### DomainRestriction
The domain the crawler will be restricted to.
i.e. if you set this to example.com then subdomain.example.com will not be crawled

### Depth
This is used to decide how 'deep' to crawl down a website, the starting value is 0 and any subsequent fetch requests will add one.

Let's say we set this value to 1:

depth 0

example.com -> example.com/about

depth 1

example.com/about ->  example.com/careers

depth 2, this will not be crawled

example.com/careers

### WorkerCount
The maximum number of concurrent HTTP requests the crawler will make at any one time.

## How to run:

- go run .

The result of the run will be written to `/output/output.json`

## Tests

I've written tests using the standard `testing` package along with `httptest` to mock out any HTTP calls.
Each package contains its own tests for the logic it encapsulates.

The tests in `crawler/crawler_test.go` function more like integration tests, exercising the full crawling pipeline.

To run the tests simply:
- go test ./...

### Known Issues
- Would be good to modularize the code a bit, relying more on interfaces to make things easier to test and swap out
- I am currently just dumping the result into a json file locally, it's not very configurable
- Doesn't have any retry mechanism or timeouts
