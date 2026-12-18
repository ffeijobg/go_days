package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// toDuration converts a number and a unit name into a time.Duration
func toDuration(value int, unit string) time.Duration {
	switch unit {
	case "Hour":
		return time.Duration(value) * time.Hour
	case "Minute":
		return time.Duration(value) * time.Minute
	default:
		return time.Duration(value) * time.Second
	}
}

func main() {
	// Read input
	var countdownInput string
	var intervalInput string
	fmt.Scanln(&countdownInput)
	fmt.Scanln(&intervalInput)

	// Parse countdown duration input
	countdownParts := strings.Split(countdownInput, ":")
	countdownValue, _ := strconv.Atoi(countdownParts[0])
	countdownUnit := countdownParts[1]

	// Parse update interval input
	intervalParts := strings.Split(intervalInput, ":")
	intervalValue, _ := strconv.Atoi(intervalParts[0])
	intervalUnit := intervalParts[1]

	countdown := toDuration(countdownValue, countdownUnit)
	interval := toDuration(intervalValue, intervalUnit)

	fmt.Println("=== COUNTDOWN TIMER ===")
	fmt.Println("Starting countdown from", countdown)
	fmt.Println("Updates every", interval)

	// The ticks are simulated: each loop pass is one tick, with no real delay
	remaining := countdown
	updates := 0

	for {
		remaining -= interval

		if remaining <= 0 {
			fmt.Println("Time's up!")
			break
		}

		fmt.Println("Time remaining:", remaining)
		updates++
	}

	fmt.Println("=== TIMER COMPLETE ===")
	fmt.Println("Original duration:", countdown)
	fmt.Println("Update interval:", interval)
	fmt.Println("Total updates displayed:", updates)
	fmt.Println("Countdown timer finished successfully")
}
