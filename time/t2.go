package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Event struct {
	Name string
	Date time.Time
}

// parseEvent turns "name:year:month:day:hour:minute" into an Event
func parseEvent(entry string) (Event, error) {
	parts := strings.Split(strings.TrimSpace(entry), ":")
	if len(parts) != 6 {
		return Event{}, fmt.Errorf("invalid event: %q", entry)
	}

	// year, month, day, hour, minute
	var n [5]int
	for i, s := range parts[1:] {
		value, err := strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return Event{}, fmt.Errorf("invalid number in event %q: %w", entry, err)
		}
		n[i] = value
	}

	date := time.Date(n[0], time.Month(n[1]), n[2], n[3], n[4], 0, 0, time.UTC)
	return Event{Name: parts[0], Date: date}, nil
}

func main() {
	// Read input. A Scanner keeps whole lines, since event names contain spaces.
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	eventInput := scanner.Text()

	scanner.Scan()
	optionInput := scanner.Text()

	// Parse events
	var events []Event
	for _, entry := range strings.Split(eventInput, ",") {
		event, err := parseEvent(entry)
		if err != nil {
			fmt.Println(err)
			continue
		}
		events = append(events, event)
	}

	fmt.Println("=== HISTORICAL TIMELINE APPLICATION ===")
	fmt.Println("Loading historical events...")
	for _, e := range events {
		fmt.Printf("Loaded: %s - %v\n", e.Name, e.Date.Format("2006-01-02 15:04:00 +0000 UTC"))

	}

	// Sorted copy (earliest first). events keeps the input order.
	sorted := append([]Event(nil), events...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Date.Before(sorted[j].Date)
	})

	// Process each display option in the order given
	for _, option := range strings.Split(optionInput, ",") {
		switch strings.TrimSpace(option) {
		case "chronological":
			fmt.Println("=== CHRONOLOGICAL ORDER ===")
			for _, e := range sorted {
				fmt.Printf("%s: %s at %d:%02d UTC\n", e.Name, e.Date.Format("2006-1-2"), e.Date.Hour(), e.Date.Minute())
			}
		case "details":
			fmt.Println("=== DETAILED INFORMATION ===")
			for _, e := range events {
				fmt.Printf("Event: %s\n", e.Name)
				fmt.Printf("  Date: %s\n", e.Date.Format("2006-1-2"))
				fmt.Printf("  Time: %d:%02d UTC\n", e.Date.Hour(), e.Date.Minute())
				fmt.Printf("  Weekday: %s\n", e.Date.Weekday())
				fmt.Printf("  Unix timestamp: %d\n", e.Date.Unix())
			}
		case "summary":
			fmt.Println("=== TIMELINE SUMMARY ===")
			fmt.Printf("Total events: %d\n", len(events))
			if len(events) > 0 {
				earliest, latest := sorted[0], sorted[len(sorted)-1]
				fmt.Printf("Earliest event: %s (%d)\n", earliest.Name, earliest.Date.Year())
				fmt.Printf("Latest event: %s (%d)\n", latest.Name, latest.Date.Year())
				fmt.Printf("Time span: %d years\n", latest.Date.Year()-earliest.Date.Year())
			}
		case "years":
			fmt.Println("=== EVENTS BY DECADE ===")
			// Names keep the input order; decades print earliest first
			names := make(map[int][]string)
			var decades []int
			for _, e := range events {
				decade := e.Date.Year() / 10 * 10
				if names[decade] == nil {
					decades = append(decades, decade)
				}
				names[decade] = append(names[decade], e.Name)
			}
			sort.Ints(decades)
			for _, decade := range decades {
				fmt.Printf("%ds: %s\n", decade, strings.Join(names[decade], ","))
			}
		}
	}

	fmt.Println("Historical timeline processing completed")
}
