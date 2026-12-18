package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func main() {
	// Read input
	var exerciseInput string
	var restInput string
	fmt.Scanln(&exerciseInput)
	fmt.Scanln(&restInput)

	// Parse exercises from input
	exerciseEntries := strings.Split(exerciseInput, ",")

	// Parse rest period from input
	restParts := strings.Split(restInput, ":")

	units := map[string]time.Duration{
		"Second": time.Second,
		"Minute": time.Minute,
		"Hour":   time.Hour,
	}

	restValue, _ := strconv.Atoi(restParts[0])
	rest := time.Duration(restValue) * units[restParts[1]]

	fmt.Println("=== WORKOUT SESSION TIMER ===")
	fmt.Println("Setting up workout session...")

	var names []string
	var durations []time.Duration
	var totalExercise time.Duration
	longest, shortest := 0, 0 // positions in the slices

	for i, entry := range exerciseEntries {
		parts := strings.Split(entry, ":")
		value, _ := strconv.Atoi(parts[1])
		duration := time.Duration(value) * units[parts[2]]

		names = append(names, parts[0])
		durations = append(durations, duration)
		totalExercise += duration

		if duration > durations[longest] {
			longest = i
		}
		if duration < durations[shortest] {
			shortest = i
		}

		fmt.Printf("Exercise: %s - Duration: %v\n", parts[0], duration)
	}
	fmt.Printf("Rest period between exercises: %v\n", rest)

	fmt.Println("=== SESSION BREAKDOWN ===")
	for i, name := range names {
		fmt.Printf("%s: %.0f seconds\n", name, durations[i].Seconds())
	}
	fmt.Printf("Rest periods: %.0f seconds each\n", rest.Seconds())

	count := len(durations)
	totalRest := rest * time.Duration(count-1)
	session := totalExercise + totalRest
	average := totalExercise / time.Duration(count)

	fmt.Println("=== TIMING CALCULATIONS ===")
	fmt.Println("Total exercise time:", totalExercise)
	fmt.Println("Total rest time:", totalRest)
	fmt.Println("Complete session duration:", session)

	fmt.Println("=== SESSION STATISTICS ===")
	fmt.Println("Number of exercises:", count)
	fmt.Printf("Longest exercise: %s (%v)\n", names[longest], durations[longest])
	fmt.Printf("Shortest exercise: %s (%v)\n", names[shortest], durations[shortest])
	fmt.Printf("Average exercise duration: %.0f seconds\n", average.Seconds())

	fmt.Println("=== TIME CONVERSIONS ===")
	fmt.Printf("Session duration in minutes: %.2f\n", session.Minutes())
	fmt.Printf("Session duration in hours: %.2f\n", session.Hours())

	fmt.Println("Workout session timer configured successfully")
}
