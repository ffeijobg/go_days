package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func main() {
	// Read input
	var startInfo string
	var taskInfo string
	fmt.Scanln(&startInfo)
	fmt.Scanln(&taskInfo)

	// Parse start time information
	startParts := strings.Split(startInfo, ":")
	year, _ := strconv.Atoi(startParts[0])
	month, _ := strconv.Atoi(startParts[1])
	day, _ := strconv.Atoi(startParts[2])
	hour, _ := strconv.Atoi(startParts[3])
	minute, _ := strconv.Atoi(startParts[4])

	// Create project start time
	startTime := time.Date(year, time.Month(month), day, hour, minute, 0, 0, time.UTC)

	// Parse task information
	taskEntries := strings.Split(taskInfo, ",")

	units := map[string]time.Duration{
		"Hour": time.Hour,
		"Day":  24 * time.Hour,
		"Week": 7 * 24 * time.Hour,
	}

	fmt.Println("=== PROJECT DEADLINE CALCULATOR ===")
	fmt.Println("Project start time:", startTime)

	var names []string
	var durations []time.Duration
	var starts, ends []time.Time
	longest, shortest := 0, 0 // positions in the slices
	current := startTime

	for i, entry := range taskEntries {
		parts := strings.Split(entry, ":")
		value, _ := strconv.Atoi(parts[1])
		duration := time.Duration(value) * units[parts[2]]
		end := current.Add(duration)

		names = append(names, parts[0])
		durations = append(durations, duration)
		starts = append(starts, current)
		ends = append(ends, end)

		if duration > durations[longest] {
			longest = i
		}
		if duration < durations[shortest] {
			shortest = i
		}

		fmt.Println("Task:", parts[0])
		fmt.Println(" Duration:", duration)
		fmt.Println(" Start:", current)
		fmt.Println(" End:", end)

		current = end // the next task starts where this one ends
	}

	total := current.Sub(startTime)

	fmt.Println("=== PROJECT TIMELINE ===")
	fmt.Println("Project start:", startTime)
	fmt.Println("Project end:", current)
	fmt.Println("Total project duration:", total)

	fmt.Println("=== TASK ANALYSIS ===")
	fmt.Println("Number of tasks:", len(names))
	fmt.Printf("Longest task: %s (%v)\n", names[longest], durations[longest])
	fmt.Printf("Shortest task: %s (%v)\n", names[shortest], durations[shortest])

	fmt.Println("=== TASK TRANSITIONS ===")
	for i := 1; i < len(names); i++ {
		fmt.Printf("%s to %s: %v\n", names[i-1], names[i], starts[i].Sub(ends[i-1]))
	}

	fmt.Println("=== PROJECT STATISTICS ===")
	fmt.Println("Total working days:", total.Hours()/24)
	fmt.Println("Total working hours:", total.Hours())
	fmt.Printf("Project spans %d calendar days\n", int(total.Hours()/24))

	fmt.Println("Project timeline calculation completed successfully")
}
