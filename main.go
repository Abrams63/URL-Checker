package main

import (
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/fatih/color"
	"github.com/schollz/progressbar/v3"
)

const numWorkers = 10

func main() {
	// 1. Read websites from file
	urls, err := readLines("websites.txt")
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(color.CyanString("\n🚀 Starting Concurrent URL Checker..."))
	fmt.Printf("Checking %d websites using %d workers...\n\n", len(urls), numWorkers)

	// 2. Setup channels
	jobs := make(chan string, len(urls))
	results := make(chan CheckResult, len(urls))

	// 3. Start workers
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			worker(&wg, jobs, results)
		}(i)
	}

	// 4. Send jobs
	for _, u := range urls {
		jobs <- u
	}
	close(jobs)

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

	// Close results channel when all workers are done
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var allResults []CheckResult
	start := time.Now()

	for res := range results {
		allResults = append(allResults, res)
		bar.Add(1)
	}

	fmt.Println() // Newline after progress bar

	// Sort results by duration for better readability
	sort.Slice(allResults, func(i, j int) bool {
		return allResults[i].Duration < allResults[j].Duration
	})

	// 6. Print fancy table
	printResultsTable(allResults)

	totalDuration := time.Since(start)
	fmt.Println(color.GreenString("\n✨ Done in %v\n", totalDuration))
}
