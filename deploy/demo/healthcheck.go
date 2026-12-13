package main

import (
	"net/http"
	"os"
	"time"
)

func main() {
	url := os.Getenv("OCTARQ_HEALTHCHECK_URL")
	if url == "" {
		url = "http://127.0.0.1:8080/api/health"
	}
	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		os.Exit(1)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		os.Exit(1)
	}
}
