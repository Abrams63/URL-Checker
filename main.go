package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sort"
	"sync"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
)

func main() {
	// 0. CLI flags
	filePath := flag.String("file", "websites.txt", "path to the file with URLs (one per line)")
	numWorkers := flag.Int("workers", 10, "number of concurrent workers")
	timeout := flag.Duration("timeout", 5*time.Second, "request timeout per website")
	flag.Parse()

	if *numWorkers < 1 {
		fmt.Println("Error: -workers must be at least 1")
		os.Exit(2)
	}
	if *timeout <= 0 {
		fmt.Println("Error: -timeout must be positive")
		os.Exit(2)
	}

	// 1. Read websites from file
	urls, err := readLines(*filePath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	// Cancel everything on Ctrl+C / SIGTERM, but still print what was checked.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		// Restore default handling: a second Ctrl+C kills the program at once.
		stop()
	}()

	fmt.Println(color.CyanString("\n🚀 Starting Concurrent URL Checker..."))
	fmt.Printf("Checking %d websites using %d workers...\n\n", len(urls), *numWorkers)

	start := time.Now()

	// 2. Setup channels: small buffers, memory does not grow with the list size
	jobs := make(chan string, *numWorkers)
	results := make(chan CheckResult, *numWorkers)

	// 3. Start workers sharing one HTTP client (and one connection pool)
	client := newHTTPClient(*timeout, *numWorkers)
	var wg sync.WaitGroup
	for i := 0; i < *numWorkers; i++ {
		wg.Add(1)
		go worker(ctx, &wg, client, jobs, results)
	}

	// 4. Send jobs from a separate goroutine so results are read concurrently
	go func() {
		defer close(jobs)
		for _, u := range urls {
			select {
			case jobs <- u:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Close results channel when all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	// 5. Progress Bar and Result Collection
	bar := progressbar.NewOptions(len(urls),
		progressbar.OptionEnableColorCodes(true),
		progressbar.OptionShowBytes(false),
		progressbar.OptionSetWidth(30),
		progressbar.OptionSetDescription("[cyan]Checking sites...[reset]"),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "[green]=[reset]",
			SaucerHead:    "[green]>[reset]",
			SaucerPadding: " ",
			BarStart:      "[",
			BarEnd:        "]",
		}))

	allResults := make([]CheckResult, 0, len(urls))
	for res := range results {
		allResults = append(allResults, res)
		_ = bar.Add(1)
	}

	fmt.Println() // Newline after progress bar

	interrupted := ctx.Err() != nil
	if interrupted {
		fmt.Println(color.YellowString("\n⚠️  Interrupted: showing %d of %d checked websites", len(allResults), len(urls)))
	}

	// Sort results by duration for better readability
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].Duration < allResults[j].Duration
	})

	// 6. Print fancy table
	printResultsTable(allResults)

	totalDuration := time.Since(start)
	fmt.Println(color.GreenString("\n✨ Done in %v\n", totalDuration.Round(time.Millisecond)))

	if interrupted {
		os.Exit(130)
	}
}
