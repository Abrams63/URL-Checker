package main

import "time"

// CheckResult holds the result of a URL check
type CheckResult struct {
	URL      string
	Status   int
	Duration time.Duration
	Error    error
}
