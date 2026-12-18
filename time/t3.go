package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// // parseEvent turns "name:year:month:day:hour:minute" into an Event
// func parseEvent(entry string) (time, error) {
// 	parts := strings.Split(strings.TrimSpace(entry), ":")
// 	if len(parts) != 5 {
// 		return Event{}, fmt.Errorf("invalid event: %q", entry)
// 	}

// 	date := time.Date(parts[0], time.Month(parts[1]), parts[2], parts[3], parts[4], 0, 0, time.UTC)
// 	return date, nil
// }

func main() {
	// Read input
	var dateInput string
	var formatInput string
	fmt.Scanln(&dateInput)
	fmt.Scanln(&formatInput)

	// Parse date components by splitting on colons
	dateComponents := strings.Split(dateInput, ":")

	// Convert string components to integers
	year, _ := strconv.Atoi(dateComponents[0])
	month, _ := strconv.Atoi(dateComponents[1])
	day, _ := strconv.Atoi(dateComponents[2])
	hour, _ := strconv.Atoi(dateComponents[3])
	minute, _ := strconv.Atoi(dateComponents[4])

	// Create time.Time object
	sourceTime := time.Date(year, time.Month(month), day, hour, minute, 0, 0, time.UTC)

	// Parse format requests
	formatRequests := strings.Split(formatInput, ",")

	// TODO: Write your code below
	// Display the application header
	fmt.Println("=== DATE/TIME FORMATTER ===")

	// Display the source time
	fmt.Println("Source time:", sourceTime)
	// Process each format request and display formatted outputs
	fmt.Println("Formatted outputs:")
	for _, option := range formatRequests {
		switch strings.TrimSpace(option) {
		case "iso":
			fmt.Println("ISO format:", sourceTime.Format("2006-01-02"))
		case "american":
			fmt.Println("American format:", sourceTime.Format("01/02/2006"))
		case "european":
			fmt.Println("European format:", sourceTime.Format("02/01/2006"))
		case "long":
			fmt.Println("Long format:", sourceTime.Format("January 2, 2006"))
		case "time12":
			fmt.Println("12-hour time:", sourceTime.Format("3:04 PM"))
		case "time24":
			fmt.Println("24-hour time:", sourceTime.Format("15:04"))
		case "full":
			fmt.Println("Full format:", sourceTime.Format("Monday, January 2, 2006 at 3:04 PM"))
		case "compact":
			fmt.Println("Compact format:", sourceTime.Format("20060102"))
		}
	}
	// Calculate and display statistics
	fmt.Println("=== FORMATTING SUMMARY ===")
	fmt.Printf("Total formats applied: %d\n", len(formatRequests))
	fmt.Printf("Date components: %v\n", sourceTime.Format("2006-1-2"))
	fmt.Printf("Time components: %d:%d\n", hour, minute)
	// Display reference information
	fmt.Println("=== REFERENCE DATE INFO ===")
	fmt.Println("Go uses reference date: Mon Jan 2 15:04:05 MST 2006")
	fmt.Println("This represents: January 2nd, 2006 at 3:04:05 PM")
	fmt.Println("Layout patterns arrange these components as needed")
	// Display completion message
	fmt.Println("Date formatting completed using Go's layout system")

}
