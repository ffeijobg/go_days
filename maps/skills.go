package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	// bufio reads whole lines, so skill names containing spaces still work
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan() // expected count: reference only, never used
	scanner.Scan()
	skillsStr := scanner.Text()

	// Initialize skill set with starter skills
	skillSet := map[string]struct{}{
		"Programming":     struct{}{},
		"Problem Solving": struct{}{},
		"Communication":   struct{}{},
	}

	// No empty-input guard: Split("", ",") returns [""], one empty skill,
	// which is what the exercise expects
	skills := strings.Split(skillsStr, ",")

	newSkills := 0
	for _, skill := range skills {
		skill = strings.TrimSpace(skill)
		if _, exists := skillSet[skill]; exists {
			fmt.Printf("Already mastered: %s\n", skill)
		} else {
			skillSet[skill] = struct{}{}
			newSkills++
			fmt.Printf("Learning new skill: %s\n", skill)
		}
	}

	fmt.Printf("Skills processed: %d\n", len(skills))
	fmt.Printf("New skills learned: %d\n", newSkills)
	fmt.Printf("Total skills mastered: %d\n", len(skillSet))

	// Sort for consistent output
	names := make([]string, 0, len(skillSet))
	for name := range skillSet {
		names = append(names, name)
	}
	sort.Strings(names)

	fmt.Println("Complete skill set:")
	for _, name := range names {
		fmt.Printf("✓ %s\n", name)
	}
}
