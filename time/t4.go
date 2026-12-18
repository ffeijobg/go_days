package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	// Create scanner for reading input lines
	scanner := bufio.NewScanner(os.Stdin)

	// Read log entries
	scanner.Scan()
	logEntries := scanner.Text()

	// Read layout patterns
	scanner.Scan()
	layoutPatterns := scanner.Text()

	// Parse inputs
	entries := strings.Split(logEntries, ",")
	layouts := strings.Split(layoutPatterns, ",")

	// Initialize counters for statistics
	totalEntries := len(entries)
	successfulParses := 0
	failedParses := 0
	layoutUsage := make(map[string]int)
	var parsedTimes []time.Time

	// Display the application header and processing status
	fmt.Println("=== LOG TIMESTAMP PARSER ===")
	fmt.Println("Processing log entries with multiple timestamp formats...")

	// Process each log entry
	for _, entry := range entries {
		// Split on the first colon only, so colons in the message are kept
		timestamp, message, _ := strings.Cut(entry, ":")

		parsed := false
		for _, layout := range layouts {
			parsedTime, err := time.Parse(layout, timestamp)
			if err != nil {
				continue // try the next layout
			}

			fmt.Printf("Parsed: %s -> %v (using layout: %s)\n", timestamp, parsedTime, layout)
			fmt.Printf(" Message: %s\n", message)

			successfulParses++
			layoutUsage[layout]++
			parsedTimes = append(parsedTimes, parsedTime)
			parsed = true
			break
		}

		if !parsed {
			fmt.Printf("Failed to parse: %s - no matching layout found\n", timestamp)
			failedParses++
		}
	}

	// Display parsing statistics
	fmt.Println("=== PARSING RESULTS ===")
	fmt.Printf("Total log entries processed: %d\n", totalEntries)
	fmt.Printf("Successfully parsed timestamps: %d\n", successfulParses)
	fmt.Printf("Failed parsing attempts: %d\n", failedParses)

	// Display layout usage in the order the layouts were given
	fmt.Println("Layout pattern usage:")
	for _, layout := range layouts {
		fmt.Printf(" %s: %d times\n", layout, layoutUsage[layout])
	}

	// Display chronological analysis
	if len(parsedTimes) > 0 {
		earliest, latest := parsedTimes[0], parsedTimes[0]
		for _, t := range parsedTimes[1:] {
			if t.Before(earliest) {
				earliest = t
			}
			if t.After(latest) {
				latest = t
			}
		}

		fmt.Println("=== CHRONOLOGICAL ANALYSIS ===")
		fmt.Println("Earliest timestamp:", earliest)
		fmt.Println("Latest timestamp:", latest)
		fmt.Println("Time span covered:", latest.Sub(earliest))
	}

	// Display completion message
	fmt.Println("Log parsing completed - timestamps converted to time objects")
}
