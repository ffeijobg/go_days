package main

import (
	"fmt"
	"strings"
)

func main() {
	// Read input
	var teamMembersInput string
	var peopleToCheckInput string
	fmt.Scanln(&teamMembersInput)
	fmt.Scanln(&peopleToCheckInput)

	// Parse input strings
	teamMembers := strings.Split(teamMembersInput, ",")
	peopleToCheck := strings.Split(peopleToCheckInput, ",")

	// TODO: Write your code below
	// Create a set using map[string]struct{}
	// Add team members to the set
	// Check each person using the comma ok idiom
	// Display verification results and summary
	teamSet := make(map[string]struct{})
	//nonTeamSet := make(map[string]struct{})

	found_count := 0
	not_found_count := 0

	for _, member := range teamMembers {
		member = strings.TrimSpace(member)
		if _, exists := teamSet[member]; !exists {
			teamSet[member] = struct{}{}
		}
	}

	for _, member := range peopleToCheck {
		member = strings.TrimSpace(member)
		if _, isMember := teamSet[member]; isMember {
			fmt.Printf("%s is on the team\n", member)
			found_count++
		} else {
			//nonTeamSet[member] = struct{}{}
			fmt.Printf("%s is not on the team\n", member)
			not_found_count++
		}
	}

	fmt.Printf("Team size: %d\n", len(teamSet))
	fmt.Printf("People checked: %d\n", len(peopleToCheck))
	fmt.Printf("Team members found: %d\n", found_count)
	fmt.Printf("Non-team members: %d\n", not_found_count)
}
