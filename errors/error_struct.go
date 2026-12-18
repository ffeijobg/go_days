package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// 1. Create APIError struct with Code, Field, Message fields
type APIError struct {
	Code    int
	Field   string
	Message string
}

// 2. Implement Error() method for APIError
func (e APIError) Error() string {
	return fmt.Sprintf("API error %d: %s (field: %s)", e.Code, e.Message, e.Field)
}

func main() {
	// Read input
	var apiDetails string
	var systemContext string
	fmt.Scanln(&apiDetails)
	fmt.Scanln(&systemContext)

	// Parse inputs
	apiParts := strings.Split(apiDetails, ",")
	endpoint := apiParts[0]
	method := apiParts[1]
	errorCodeStr := apiParts[2]
	errorField := apiParts[3]

	contextParts := strings.Split(systemContext, ",")
	serviceName := contextParts[0]
	requestID := contextParts[1]

	// Convert error code to integer
	errorCode, _ := strconv.Atoi(errorCodeStr)

	// 3. Create APIError instance based on error code
	var message string
	switch errorCode {
	case 400:
		message = "invalid request data"
	case 401:
		message = "authentication required"
	case 404:
		message = "resource not found"
	case 500:
		message = "internal server error"
	default:
		message = "unknown error"
	}
	apiErr := APIError{
		Code:    errorCode,
		Field:   errorField,
		Message: message,
	}

	// 4. Create wrapped errors (endpoint-level and service-level)
	endpointErr := fmt.Errorf("%s %s failed: %w", method, endpoint, apiErr)
	svcErr := fmt.Errorf("%s request %s failed: %w", serviceName, requestID, endpointErr)

	// 5. Use errors.As to extract APIError from wrapped error chain
	var extracted APIError
	ok := errors.As(svcErr, &extracted)
	if ok {
		fmt.Println("API error extracted successfully")
	} else {
		fmt.Println("Failed to extract API error")
	}

	// 6. Display extracted error details
	if ok {
		fmt.Println("Extracted Error Details:")
		fmt.Printf("Code: %d\n", extracted.Code)
		fmt.Printf("Field: %s\n", extracted.Field)
		fmt.Printf("Message: %s\n", extracted.Message)
		fmt.Printf("Full error: %s\n", extracted.Error())
	}

	// 7. Display error chain and final analysis
	fmt.Println("Error Chain:")
	fmt.Printf("Original: %s\n", apiErr)
	fmt.Printf("Endpoint level: %s\n", endpointErr)
	fmt.Printf("Service level: %s\n", svcErr)

	category := "Unknown"
	switch {
	case errorCode >= 400 && errorCode <= 499:
		category = "Client Error"
	case errorCode >= 500 && errorCode <= 599:
		category = "Server Error"
	}

	fmt.Println("Error Analysis:")
	fmt.Printf("Service: %s\n", serviceName)
	fmt.Printf("Request ID: %s\n", requestID)
	fmt.Printf("Endpoint: %s %s\n", method, endpoint)
	fmt.Printf("HTTP Status: %d\n", errorCode)
	fmt.Printf("Problem Field: %s\n", errorField)
	fmt.Printf("Error Category: %s\n", category)
}
