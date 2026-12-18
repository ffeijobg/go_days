package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func countWords(text string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(text) {
		counts[strings.ToLower(w)]++ // missing key starts at 0
	}
	return counts
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// Read the full line of text (including spaces)
	scanner.Scan()
	text := scanner.Text()

	// Read the threshold value
	scanner.Scan()
	threshold, _ := strconv.Atoi(strings.TrimSpace(scanner.Text()))

	counts := countWords(text)

	// All words in alphabetical order
	words := make([]string, 0, len(counts))
	for w := range counts {
		words = append(words, w)
	}
	sort.Strings(words)

	fmt.Println("Word Frequency Analysis:")

	filtered := 0
	topWord, topCount := "", 0
	for _, w := range words {
		c := counts[w]
		if c >= threshold {
			fmt.Printf("%s: %d\n", w, c)
			filtered++
		}
		// Strict > keeps the alphabetically first word on ties
		if c > topCount {
			topWord, topCount = w, c
		}
	}

	fmt.Printf("Total unique words: %d\n", len(counts))
	fmt.Printf("Words above threshold: %d\n", filtered)
	if len(counts) > 0 {
		fmt.Printf("Most frequent word: %s (%d times)\n", topWord, topCount)
	}
}
