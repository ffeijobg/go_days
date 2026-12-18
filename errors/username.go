package main

import (
	"fmt"
	"strconv"
	"strings"
)

// 1. Create ValidationError struct with Field and Message fields
type ValidationError struct {
	Field   string
	Message string
}

// 2. Implement Error() method for ValidationError
func (e ValidationError) Error() string {
	return fmt.Sprintf("Validation failed for %s: %s", e.Field, e.Message)
}

// 3. Create validateUser function that returns ValidationError if validation fails
func validateUser(username string, email string, age int, minLength int, maxAge int) error {
	if len(username) < minLength {
		return ValidationError{"username", fmt.Sprintf("must be at least %d characters", minLength)}
	}
	if !strings.Contains(email, "@") {
		return ValidationError{"email", "must contain @ symbol"}
	}
	if age < 18 || age > maxAge {
		return ValidationError{"age", fmt.Sprintf("must be between 18 and %d", maxAge)}
	}
	return nil
}

func main() {
	// Read input
	var userData string
	var validationRules string
	fmt.Scanln(&userData)
	fmt.Scanln(&validationRules)

	// Parse user data
	userParts := strings.Split(userData, ",")
	username := userParts[0]
	email := userParts[1]
	ageStr := userParts[2]

	// Parse validation rules
	ruleParts := strings.Split(validationRules, ",")
	minUsernameLength, _ := strconv.Atoi(ruleParts[0])
	maxAge, _ := strconv.Atoi(ruleParts[1])

	// Convert age to integer
	age, _ := strconv.Atoi(ageStr)

	// TODO: Write your code below

	// 4. Call validateUser function and handle the result
	err := validateUser(username, email, age, minUsernameLength, maxAge)

	status := "PASSED"
	if err != nil {
		status = "FAILED"
		fmt.Println(err.Error())
	} else {
		fmt.Println("User validation successful")
	}

	fmt.Println("Validation Summary:")
	fmt.Printf("Username: %s\n", username)
	fmt.Printf("Email: %s\n", email)
	fmt.Printf("Age: %d\n", age)
	fmt.Printf("Status: %s\n", status)
}
