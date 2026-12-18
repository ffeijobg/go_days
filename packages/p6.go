package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// stringutil functions (defined inline since we can't use separate files;
// in a real project these would live in their own "stringutil" package)

// Reverse returns the string with its characters in reverse order
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// ToUpper returns the string converted to uppercase
func ToUpper(s string) string {
	return strings.ToUpper(s)
}

// ToLower returns the string converted to lowercase
func ToLower(s string) string {
	return strings.ToLower(s)
}

// Length returns the length of the string
func Length(s string) int {
	return len(s)
}

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	functionSpecs := scanner.Text()

	scanner.Scan()
	testStrings := scanner.Text()

	// Parse function specifications
	funcList := strings.Split(functionSpecs, ",")

	// Parse test strings
	testList := strings.Split(testStrings, "|")

	fmt.Println("=== STRINGUTIL PACKAGE DEMONSTRATION ===")
	fmt.Println("Available functions in stringutil package:")
	funcCount := 0
	for _, spec := range funcList {
		parts := strings.SplitN(spec, ":", 2)
		if len(parts) != 2 {
			continue
		}
		fmt.Printf("- %s: %s\n", strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		funcCount++
	}

	fmt.Println("Testing stringutil functions:")
	calls := 0
	longest, shortest := "", ""
	for i, t := range testList {
		fmt.Printf("Testing with: \"%s\"\n", t)
		fmt.Printf(" stringutil.Reverse: \"%s\"\n", Reverse(t))
		fmt.Printf(" stringutil.ToUpper: \"%s\"\n", ToUpper(t))
		fmt.Printf(" stringutil.ToLower: \"%s\"\n", ToLower(t))
		fmt.Printf(" stringutil.Length: %d\n", Length(t))
		calls += 4

		if i == 0 || Length(t) > Length(longest) {
			longest = t
		}
		if i == 0 || Length(t) < Length(shortest) {
			shortest = t
		}
	}

	fmt.Println("=== STATISTICS ===")
	fmt.Printf("Total test strings processed: %d\n", len(testList))
	fmt.Printf("Functions available in package: %d\n", funcCount)
	fmt.Printf("Total function calls made: %d\n", calls)
	if len(testList) > 0 {
		fmt.Printf("Longest string: \"%s\" (length: %d)\n", longest, Length(longest))
		fmt.Printf("Shortest string: \"%s\" (length: %d)\n", shortest, Length(shortest))
	}
	fmt.Println("Package demonstration completed successfully")
}
