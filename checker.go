package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36 URL-Checker/1.0"

	// maxDrainBytes caps how much of a body we read just to allow connection
	// reuse. Larger bodies are abandoned: the connection is closed instead of
	// downloading the whole page.
	maxDrainBytes = 64 << 10
)

// newHTTPClient builds a single client shared by all workers. http.Client and
// its Transport are safe for concurrent use, so every worker shares one
// connection pool.
func newHTTPClient(timeout time.Duration, workers int) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = workers * 2
	transport.MaxIdleConnsPerHost = workers

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}
}

func worker(ctx context.Context, wg *sync.WaitGroup, client *http.Client, jobs <-chan string, results chan<- CheckResult) {
	defer wg.Done()

	for url := range jobs {
		if ctx.Err() != nil {
			return
		}
		res := checkURL(ctx, client, url)
		// A check aborted by Ctrl+C is not a real result: drop it.
		if ctx.Err() != nil {
			return
		}
		results <- res
	}
}

func checkURL(ctx context.Context, client *http.Client, urlStr string) CheckResult {
	// Ensure URL has scheme
	targetURL := urlStr
	if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
		targetURL = "https://" + urlStr
	}

	status, duration, err := doRequest(ctx, client, http.MethodHead, targetURL)

	// Some servers reject or don't implement HEAD: retry with GET.
	if err == nil && (status == http.StatusMethodNotAllowed ||
		status == http.StatusForbidden ||
		status == http.StatusNotImplemented) {
		status, duration, err = doRequest(ctx, client, http.MethodGet, targetURL)
	}

	if err != nil {
		return CheckResult{URL: urlStr, Error: err, Duration: duration}
	}

	return CheckResult{
		URL:      urlStr,
		Status:   status,
		Duration: duration,
	}
}

// doRequest sends one request and returns the status code and the time until
// the response headers arrived (server response time, not download time).
// The body is drained (up to maxDrainBytes) and closed so the TCP connection
// can go back to the keep-alive pool.
func doRequest(ctx context.Context, client *http.Client, method, url string) (int, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return 0, 0, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,*/*;q=0.8")

	start := time.Now()
	resp, err := client.Do(req)
	duration := time.Since(start)
	if err != nil {
		return 0, duration, err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxDrainBytes))

	return resp.StatusCode, duration, nil
}
