package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	// Read input using Scanner to support book titles with spaces
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	fictionBooks := scanner.Text()
	scanner.Scan()
	booksToRemove := scanner.Text()

	// Parse input strings
	fictionList := strings.Split(fictionBooks, ",")
	removeList := strings.Split(booksToRemove, ",")

	// TODO: Write your code below
	// 1. Create a set using map[string]struct{} to store fiction books
	// 2. Add each book from fictionList to the set
	// 3. Process each book in removeList and check if it exists
	// 4. Display removal process and use delete() function
	// 5. Display summary statistics
	// 6. List remaining books in the collection
	// Remember to sort remaining books for consistent output
	bookSet := make(map[string]struct{})

	removed_count := 0
	not_removed_count := 0

	for _, book := range fictionList {
		book = strings.TrimSpace(book)
		if _, exists := bookSet[book]; !exists {
			bookSet[book] = struct{}{}
		}
	}

	for _, book := range removeList {
		book = strings.TrimSpace(book)
		if _, exists := bookSet[book]; exists {
			delete(bookSet, book)
			fmt.Printf("Removing: %s\n", book)
			removed_count++
		} else {
			//nonTeamSet[member] = struct{}{}
			fmt.Printf("Not found: %s\n", book)
			not_removed_count++
		}
	}

	fmt.Printf("Initial collection size: %d\n", len(fictionList))
	fmt.Printf("Removal requests: %d\n", len(removeList))
	fmt.Printf("Books successfully removed: %d\n", removed_count)
	fmt.Printf("Books not found: %d\n", not_removed_count)
	fmt.Printf("Final collection size: %d\n", len(bookSet))

	names := make([]string, 0, len(bookSet))
	for name := range bookSet {
		names = append(names, name)
	}
	sort.Strings(names)

	fmt.Printf("Remaining books in fiction collection:\n")
	if len(names) > 0 {
		for _, name := range names {
			fmt.Printf("- %s\n", name)
		}
	} else {
		fmt.Printf("- Collection is empty\n")
	}
}
