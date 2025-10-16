package config

import (
	"errors"
	"flag"
	"log"
)

const (
	DefaultRequests    = 1
	DefaultConcurrency = 1
)

type Config struct {
	URL         string
	Requests    int
	Concurrency int
}

func Load() (*Config, error) {
	url := flag.String("url", "", "Target service URL")
	requests := flag.Int("requests", DefaultRequests, "Total number of requests")
	concurrency := flag.Int("concurrency", DefaultConcurrency, "Number of concurrent requests")

	flag.Parse()

	if err := validateURL(*url); err != nil {
		return nil, err
	}

	logDefaultValues()

	return &Config{
		URL:         *url,
		Requests:    *requests,
		Concurrency: *concurrency,
	}, nil
}

func validateURL(url string) error {
	if url == "" {
		return errors.New("parameter --url is required")
	}
	return nil
}

func logDefaultValues() {
	wasSet := make(map[string]bool)
	flag.Visit(func(f *flag.Flag) {
		wasSet[f.Name] = true
	})

	if !wasSet["requests"] {
		log.Printf("Using default value for requests: %d\n", DefaultRequests)
	}
	if !wasSet["concurrency"] {
		log.Printf("Using default value for concurrency: %d\n", DefaultConcurrency)
	}
}
