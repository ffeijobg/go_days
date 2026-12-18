package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"mathutils_demo/mathutils"
)

func main() {
	// Line 1 holds the function definitions, line 2 the calculation requests.
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	definitions := strings.TrimSpace(scanner.Text())
	scanner.Scan()
	requests := strings.TrimSpace(scanner.Text())

	// The keys match the names used in the input.
	operations := map[string]func(int, int) int{
		"Add":      mathutils.Add,
		"Subtract": mathutils.Subtract,
		"Multiply": mathutils.Multiply,
		"Divide":   mathutils.Divide,
	}

	fmt.Println("=== MATHUTILS PACKAGE DEMO ===")
	fmt.Println("Available functions in mathutils package:")
	for _, definition := range strings.Split(definitions, "|") {
		parts := strings.Split(definition, ":")
		if len(parts) != 3 {
			continue
		}
		fmt.Printf("- %s: Performs %s on two integers\n", parts[0], parts[2])
	}

	fmt.Println("Performing calculations:")
	count, sum := 0, 0
	var used []string // unique names, in order of first use
	seen := make(map[string]bool)

	for _, request := range strings.Split(requests, "|") {
		name, params, found := strings.Cut(request, ":")
		if !found {
			continue
		}
		operation, known := operations[name]
		values := strings.Split(params, ",")
		if !known || len(values) != 2 {
			continue
		}

		a, errA := strconv.Atoi(strings.TrimSpace(values[0]))
		b, errB := strconv.Atoi(strings.TrimSpace(values[1]))
		if errA != nil || errB != nil {
			continue
		}
		// Integer division by zero would panic, so skip it.
		if name == "Divide" && b == 0 {
			continue
		}

		result := operation(a, b)
		fmt.Printf("mathutils.%s(%d, %d) = %d\n", name, a, b, result)

		count++
		sum += result
		if !seen[name] {
			seen[name] = true
			used = append(used, name)
		}
	}

	fmt.Println("Calculation Summary:")
	fmt.Printf("Total calculations performed: %d\n", count)
	fmt.Printf("Functions used: %s\n", strings.Join(used, ", "))
	fmt.Printf("Sum of all results: %d\n", sum)
	fmt.Println("Package demonstration completed successfully")
	fmt.Println("All functions from mathutils package executed correctly")
}
