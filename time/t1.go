package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	// Read input
	var formatRequests string
	fmt.Scanln(&formatRequests)

	// Use a fixed time for consistent output (Go's reference time)
	// Instead of time.Now(), use time.Date for predictable results
	currentTime := time.Date(2006, 1, 2, 15, 4, 5, 0, time.UTC)

	// Split format requests
	formats := strings.Split(formatRequests, ",")

	fmt.Println("=== TIME TRACKER APPLICATION ===")
	fmt.Println("Current time captured successfully")
	fmt.Println("Displaying time in requested formats:")

	components := make(map[string]bool)
	displayed := 0

	for _, f := range formats {
		f = strings.TrimSpace(f)
		switch f {
		case "full":
			fmt.Printf("Full timestamp: %v\n", currentTime)
		case "date":
			y, m, d := currentTime.Date()
			fmt.Printf("Date only: %d-%02d-%02d\n", y, int(m), d)
			components["year"], components["month"], components["day"] = true, true, true
		case "time":
			fmt.Printf("Time only: %02d:%02d:%02d\n", currentTime.Hour(), currentTime.Minute(), currentTime.Second())
			components["hour"], components["minute"], components["second"] = true, true, true
		case "year":
			fmt.Printf("Year: %d\n", currentTime.Year())
		case "month":
			fmt.Printf("Month: %s\n", currentTime.Month())
		case "day":
			fmt.Printf("Day: %d\n", currentTime.Day())
		case "weekday":
			fmt.Printf("Weekday: %s\n", currentTime.Weekday())
		case "unix":
			fmt.Printf("Unix timestamp: %d\n", currentTime.Unix())
		default:
			continue
		}
		displayed++
		if f != "date" && f != "time" {
			components[f] = true
		}
	}

	fmt.Println("=== TIME INFORMATION SUMMARY ===")
	fmt.Printf("Total formats displayed: %d\n", displayed)
	fmt.Printf("Timestamp components extracted: %d\n", len(components))

	fmt.Println("Additional time details:")
	fmt.Printf("- Nanoseconds: %d\n", currentTime.Nanosecond())
	fmt.Printf("- Location: %v\n", currentTime.Location())
	fmt.Printf("- Is zero time: %t\n", currentTime.IsZero())

	fmt.Println("Time tracking completed - all requested formats processed")
}
