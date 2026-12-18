package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	// Read full lines using bufio.Scanner (handles song titles with spaces)
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	rockSongs := scanner.Text()
	scanner.Scan()
	popSongs := scanner.Text()

	// Create sets using Go idiom map[string]struct{}
	rockSet := make(map[string]struct{})
	popSet := make(map[string]struct{})

	// Parse input strings and populate sets
	rockList := strings.Split(rockSongs, ",")
	popList := strings.Split(popSongs, ",")

	// Add songs to their respective sets
	for _, song := range rockList {
		song = strings.TrimSpace(song)
		rockSet[song] = struct{}{}
	}

	for _, song := range popList {
		song = strings.TrimSpace(song)
		popSet[song] = struct{}{}
	}

	// Display rock playlist analysis (sort songs for consistent output)
	rocks := make([]string, 0, len(rockSet))
	for name := range rockSet {
		rocks = append(rocks, name)
	}
	sort.Strings(rocks)
	fmt.Printf("Rock Playlist Analysis:\n")
	fmt.Printf("Total rock songs: %d\n", len(rockSet))
	fmt.Printf("Songs in rock playlist:\n")
	for _, name := range rocks {
		fmt.Printf("♪ %s\n", name)
	}

	// Display pop playlist analysis (sort songs for consistent output)
	pops := make([]string, 0, len(popSet))
	for name := range popSet {
		pops = append(pops, name)
	}
	sort.Strings(pops)
	fmt.Printf("Pop Playlist Analysis:\n")
	fmt.Printf("Total pop songs: %d\n", len(popSet))
	fmt.Printf("Songs in pop playlist:\n")
	for _, name := range pops {
		fmt.Printf("♪ %s\n", name)
	}

	// Create combined playlist by merging both sets
	combinedSet := make(map[string]struct{})
	for song := range rockSet {
		combinedSet[song] = struct{}{}
	}
	for song := range popSet {
		combinedSet[song] = struct{}{}
	}

	combined := make([]string, 0, len(combinedSet))
	for name := range combinedSet {
		combined = append(combined, name)
	}
	sort.Strings(combined)
	fmt.Printf("Combined Playlist Analysis:\n")
	fmt.Printf("Total unique songs: %d\n", len(combinedSet))
	fmt.Printf("All songs in combined playlist:\n")
	for _, name := range combined {
		fmt.Printf("♫ %s\n", name)
	}

	// Display playlist summary
	fmt.Printf("Playlist Summary:\n")
	fmt.Printf("Rock songs: %d\n", len(rockSet))
	fmt.Printf("Pop songs: %d\n", len(popSet))
	fmt.Printf("Combined unique songs: %d\n", len(combinedSet))
}
