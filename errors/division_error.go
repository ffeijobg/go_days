package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type DivisionError struct {
	Dividend float64
	Divisor  float64
}

func (e DivisionError) Error() string {
	return fmt.Sprintf("division error: cannot divide %v by %v", e.Dividend, e.Divisor)
}

type ValidationError struct {
	Field string
	Value float64
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation error: invalid %s value %v", e.Field, e.Value)
}

func safeDivide(dividend, divisor float64, mode string) (float64, error) {
	if divisor == 0 {
		return 0, DivisionError{Dividend: dividend, Divisor: divisor}
	}
	if mode == "strict" && dividend < 0 {
		return 0, ValidationError{Field: "dividend", Value: dividend}
	}
	if mode == "strict" && divisor < 0 {
		return 0, ValidationError{Field: "divisor", Value: divisor}
	}
	return dividend / divisor, nil
}

func performCalculation(num1, num2 float64, calculatorName, mode string) (float64, error) {
	result, err := safeDivide(num1, num2, mode)
	if err != nil {
		return 0, fmt.Errorf("calculation failed in %s: %w", calculatorName, err)
	}
	return result, nil
}

func main() {
	// Read input
	var operationInput string
	var settingsInput string
	fmt.Scanln(&operationInput)
	fmt.Scanln(&settingsInput)

	// Parse operation input (operation,num1,num2,precision)
	operationParts := strings.Split(operationInput, ",")
	operation := operationParts[0]
	num1, _ := strconv.ParseFloat(operationParts[1], 64)
	num2, _ := strconv.ParseFloat(operationParts[2], 64)
	precision, _ := strconv.Atoi(operationParts[3])

	// Parse settings input (calculator_name,mode)
	settingsParts := strings.Split(settingsInput, ",")
	calculatorName := settingsParts[0]
	mode := settingsParts[1]

	// Perform calculation and handle result
	result, err := performCalculation(num1, num2, calculatorName, mode)
	status := "Success"
	if err != nil {
		status = "Failed"
		fmt.Printf("Calculation failed: %s\n", err)
	} else {
		fmt.Printf("Calculation successful: %.*f\n", precision, result)
	}

	// Check for specific error types in the wrapped chain
	var divErr DivisionError
	var valErr ValidationError
	isDiv := errors.As(err, &divErr)
	isVal := errors.As(err, &valErr)

	fmt.Printf("Checking for division error: %t\n", isDiv)
	fmt.Printf("Checking for validation error: %t\n", isVal)

	if isDiv {
		fmt.Println("Division Error Details:")
		fmt.Printf("Dividend: %v\n", divErr.Dividend)
		fmt.Printf("Divisor: %v\n", divErr.Divisor)
	}
	if isVal {
		fmt.Println("Validation Error Details:")
		fmt.Printf("Field: %s\n", valErr.Field)
		fmt.Printf("Value: %v\n", valErr.Value)
	}

	// Summary
	symbol := operation
	if operation == "divide" {
		symbol = "/"
	}
	fmt.Println("Calculator Summary:")
	fmt.Printf("Name: %s\n", calculatorName)
	fmt.Printf("Mode: %s\n", mode)
	fmt.Printf("Operation: %s\n", operation)
	fmt.Printf("Input: %v %s %v\n", num1, symbol, num2)
	fmt.Printf("Precision: %d decimal places\n", precision)
	fmt.Printf("Status: %s\n", status)
}
