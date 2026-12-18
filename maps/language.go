package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Read input
	var countStr string
	var languagesStr string
	fmt.Scanln(&countStr)
	fmt.Scanln(&languagesStr)

	// Convert count string to integer (used only as a fallback below)
	count, _ := strconv.Atoi(countStr)

	// Split the languages string by commas
	var languages []string
	if strings.TrimSpace(languagesStr) != "" {
		languages = strings.Split(languagesStr, ",")
	}
	if len(languages) != count {
		count = len(languages) // trust the actual input
	}

	// Create a set using map[string]struct{} idiom
	languageSet := make(map[string]struct{})

	// TODO: Write your code below
	// Process each language and check if it exists in the set
	// Use comma ok idiom: _, exists := languageSet[language]
	// Print "Added: [language]" or "Already exists: [language]"
	// Add languages to the set using empty struct literal {}
	for _, language := range languages {
		language = strings.TrimSpace(language)
		if _, exists := languageSet[language]; exists {
			fmt.Printf("Already exists: %s\n", language)
		} else {
			languageSet[language] = struct{}{}
			fmt.Printf("Added: %s\n", language)
		}
	}

	// Print summary information
	// Print total languages processed and unique languages count
	fmt.Printf("Total languages processed: %d\n", count)
	fmt.Printf("Unique languages: %d\n", len(languageSet))

	// Unique languages in alphabetical order
	names := make([]string, 0, len(languageSet))
	for name := range languageSet {
		names = append(names, name)
	}
	sort.Strings(names)

	// Print all unique languages in the set
	fmt.Println("Programming languages in set:")
	// Convert map to slice and sort for consistent output
	// List each language with "- [language]" format
	for _, name := range names {
		fmt.Printf("- %s\n", name)
	}
}
