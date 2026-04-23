package main

import (
	"crawler-main-go/config"
	"crawler-main-go/crawler"
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	cfg := config.Default()

	c := crawler.New(cfg)
	urls, err := c.Start()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Crawler error: %v\n", err)
		os.Exit(1)
	}

	if err := writeOutput(urls); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write output: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Done. Crawled %d URL(s). Results written to output/output.json\n", len(urls))
}

func writeOutput(urls []string) error {
	if err := os.MkdirAll("output", 0755); err != nil {
		return err
	}

	f, err := os.Create("output/output.json")
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(urls)
}
