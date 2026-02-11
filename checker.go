package main

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

const timeout = 5 * time.Second

func worker(wg *sync.WaitGroup, jobs <-chan string, results chan<- CheckResult) {
	defer wg.Done()
	client := &http.Client{
		Timeout: timeout,
	}

	for url := range jobs {
		results <- checkURL(client, url)
	}
}

func checkURL(client *http.Client, urlStr string) CheckResult {
	start := time.Now()
	
	// Ensure URL has scheme
	targetURL := urlStr
	if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
		targetURL = "https://" + urlStr
	}

	resp, err := client.Get(targetURL)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{URL: urlStr, Error: err, Duration: duration}
	}
	defer resp.Body.Close()

	return CheckResult{
		URL:      urlStr,
		Status:   resp.StatusCode,
		Duration: duration,
	}
}
