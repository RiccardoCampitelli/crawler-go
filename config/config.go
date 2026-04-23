package config

// Config holds the crawler configuration.
type Config struct {
	BaseURL           string
	DomainRestriction string
	Depth             int
	WorkerCount       int // maximum number of concurrent HTTP requests
}

// Default returns the default crawler configuration.
func Default() Config {
	return Config{
		BaseURL:           "https://crawlme.monzo.com/",
		DomainRestriction: "crawlme.monzo.com",
		Depth:             3,
		WorkerCount:       10,
	}
}
