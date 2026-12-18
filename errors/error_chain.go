package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	// Read input
	var fileDetails string
	var systemContext string
	fmt.Scanln(&fileDetails)
	fmt.Scanln(&systemContext)

	// Parse inputs
	fileInfo := strings.Split(fileDetails, ",")
	filename := fileInfo[0]
	operation := fileInfo[1]
	status := fileInfo[2]

	contextInfo := strings.Split(systemContext, ",")
	serviceName := contextInfo[0]
	component := contextInfo[1]

	// TODO: Write your code below
	// Create original error based on status
	var message string
	switch status {
	case "permission_denied":
		message = "permission denied"
	case "not_found":
		message = "file not found"
	case "corrupted":
		message = "file corrupted"
	default:
		message = "unknown error"
	}
	originalErr := errors.New(message)

	// Each level wraps the previous one with %w
	fileErr := fmt.Errorf("failed to %s file %s: %w", operation, filename, originalErr)
	compErr := fmt.Errorf("%s error: %w", component, fileErr)
	svcErr := fmt.Errorf("%s operation failed: %w", serviceName, compErr)

	// Print each error level
	fmt.Printf("Original error: %s\n", originalErr)
	fmt.Printf("File level: %s\n", fileErr)
	fmt.Printf("Component level: %s\n", compErr)
	fmt.Printf("Service level: %s\n", svcErr)

	// Summary
	fmt.Println("Error Chain Summary:")
	fmt.Printf("File: %s\n", filename)
	fmt.Printf("Operation: %s\n", operation)
	fmt.Printf("Component: %s\n", component)
	fmt.Printf("Service: %s\n", serviceName)
	fmt.Printf("Root cause: %s\n", originalErr)

}
