package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Student struct {
	ID    int
	Grade string
}

func main() {
	var numStudentsStr, studentData string
	fmt.Scanln(&numStudentsStr)
	fmt.Scanln(&studentData)

	students := make(map[string]Student)

	// Parse "name:id:grade,name:id:grade,..."
	if strings.TrimSpace(studentData) != "" {
		for _, entry := range strings.Split(studentData, ",") {
			parts := strings.Split(entry, ":")
			if len(parts) != 3 {
				continue
			}
			id, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil {
				continue
			}
			name := strings.TrimSpace(parts[0])
			students[name] = Student{ID: id, Grade: strings.TrimSpace(parts[2])}
		}
	}

	// Students in alphabetical order
	names := make([]string, 0, len(students))
	for name := range students {
		names = append(names, name)
	}
	sort.Strings(names)

	gradeCounts := make(map[string]int)
	highestName := ""
	highestID := -1

	for _, name := range names {
		s := students[name]
		fmt.Printf("%s: ID %d, Grade %s\n", name, s.ID, s.Grade)

		gradeCounts[s.Grade]++
		if s.ID > highestID {
			highestID = s.ID
			highestName = name
		}
	}

	// Grade statistics (A-F)
	for _, g := range []string{"A", "B", "C", "D", "F"} {
		if c, ok := gradeCounts[g]; ok {
			fmt.Printf("Grade %s: %d students\n", g, c)
		}
	}

	if len(students) > 0 {
		fmt.Printf("Highest ID: %s (%d)\n", highestName, highestID)
	}
	fmt.Printf("Total students: %d\n", len(students))
}
