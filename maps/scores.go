package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	var numOpsStr, operationsStr string
	fmt.Scanln(&numOpsStr)
	fmt.Scanln(&operationsStr)

	// Declared without initialization: both are nil
	var scores map[string]int
	var grades map[string]int

	// Look maps up by name; pointers let "init" assign a new map to the variable
	maps := map[string]*map[string]int{
		"scores": &scores,
		"grades": &grades,
	}

	if strings.TrimSpace(operationsStr) != "" {
		for _, op := range strings.Split(operationsStr, ",") {
			parts := strings.Split(op, ":")
			if len(parts) < 2 {
				continue
			}
			kind := strings.TrimSpace(parts[0])
			name := strings.TrimSpace(parts[1])

			m, ok := maps[name]
			if !ok {
				continue
			}

			switch kind {
			case "check":
				if *m == nil {
					fmt.Printf("Map %s is nil\n", name)
				} else {
					fmt.Printf("Map %s is initialized\n", name)
				}
			case "init":
				*m = make(map[string]int)
				fmt.Printf("Initialized map %s\n", name)
			case "add":
				if len(parts) != 4 {
					continue
				}
				key := strings.TrimSpace(parts[2])
				value, err := strconv.Atoi(strings.TrimSpace(parts[3]))
				if err != nil {
					continue
				}
				if *m == nil {
					fmt.Printf("Cannot add to nil map %s\n", name)
				} else {
					(*m)[key] = value
					fmt.Printf("Added %s:%d to %s\n", key, value, name)
				}
			}
		}
	}

	// Final state: scores first, grades second
	for _, name := range []string{"scores", "grades"} {
		m := *maps[name]
		if m == nil {
			fmt.Printf("Final state - %s: nil\n", name)
		} else {
			fmt.Printf("Final state - %s: %d entries\n", name, len(m))
		}
	}
}
