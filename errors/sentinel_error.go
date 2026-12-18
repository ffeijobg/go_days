package main

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrConnectionTimeout = errors.New("connection timeout")
	ErrConnectionRefused = errors.New("connection refused")
	ErrDatabaseNotFound  = errors.New("database not found")
)

func main() {
	// Read input
	var dbDetails string
	var appContext string
	fmt.Scanln(&dbDetails)
	fmt.Scanln(&appContext)

	// Parse inputs
	dbInfo := strings.Split(dbDetails, ",")
	databaseName := dbInfo[0]
	operation := dbInfo[1]
	errorType := dbInfo[2]

	ctxInfo := strings.Split(appContext, ",")
	serviceName := ctxInfo[0]
	retryCount := ctxInfo[1]

	// Create original error based on error type
	var originalErr error
	switch errorType {
	case "connection_timeout":
		originalErr = ErrConnectionTimeout
	case "connection_refused":
		originalErr = ErrConnectionRefused
	case "database_not_found":
		originalErr = ErrDatabaseNotFound
	default:
		originalErr = errors.New("unknown database error")
	}

	// Wrap with database-level and service-level context
	dbErr := fmt.Errorf("failed to %s database %s: %w", operation, databaseName, originalErr)
	svcErr := fmt.Errorf("%s database operation failed after %s retries: %w", serviceName, retryCount, dbErr)

	// Check sentinel errors through the whole chain
	isTimeout := errors.Is(svcErr, ErrConnectionTimeout)
	isRefused := errors.Is(svcErr, ErrConnectionRefused)
	isNotFound := errors.Is(svcErr, ErrDatabaseNotFound)

	fmt.Printf("Checking for connection timeout: %t\n", isTimeout)
	fmt.Printf("Checking for connection refused: %t\n", isRefused)
	fmt.Printf("Checking for database not found: %t\n", isNotFound)

	// Error chain
	fmt.Println("Error Chain:")
	fmt.Printf("Original: %s\n", originalErr)
	fmt.Printf("Database level: %s\n", dbErr)
	fmt.Printf("Service level: %s\n", svcErr)

	// Error analysis
	detected := "Unknown Error"
	switch {
	case isTimeout:
		detected = "Connection Timeout"
	case isRefused:
		detected = "Connection Refused"
	case isNotFound:
		detected = "Database Not Found"
	}

	fmt.Println("Error Analysis:")
	fmt.Printf("Database: %s\n", databaseName)
	fmt.Printf("Operation: %s\n", operation)
	fmt.Printf("Service: %s\n", serviceName)
	fmt.Printf("Retries: %s\n", retryCount)
	fmt.Printf("Error type detected: %s\n", detected)
}
