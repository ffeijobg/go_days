package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Global slice to track initialization messages
var initLog []string

func main() {
	reader := bufio.NewReader(os.Stdin)

	// Read input (bufio handles lines with spaces correctly)
	packageDefs, _ := reader.ReadString('\n')
	packageDefs = strings.TrimRight(packageDefs, "\r\n")

	mainOps, _ := reader.ReadString('\n')
	mainOps = strings.TrimRight(mainOps, "\r\n")

	// Simulate package init: parse "name:message" entries in input order
	packages := strings.Split(packageDefs, ",")
	pkgCount := 0
	for _, def := range packages {
		parts := strings.SplitN(def, ":", 2)
		if len(parts) != 2 {
			continue
		}
		logInit(strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]))
		pkgCount++
	}

	fmt.Println("=== PACKAGE INITIALIZATION SEQUENCE ===")
	for _, entry := range initLog {
		fmt.Println(entry)
	}

	fmt.Println("=== MAIN PROGRAM EXECUTION ===")
	fmt.Println("All packages initialized successfully")

	opCount := 0
	for _, op := range strings.Split(mainOps, ",") {
		op = strings.TrimSpace(op)
		if op == "" {
			continue
		}
		fmt.Printf("Executing: %s\n", op)
		initLog = append(initLog, fmt.Sprintf("[MAIN] Operation: %s", op))
		opCount++
	}

	fmt.Println("=== EXECUTION SUMMARY ===")
	fmt.Printf("Packages initialized: %d\n", pkgCount)
	fmt.Printf("Main operations executed: %d\n", opCount)
	fmt.Printf("Total log entries: %d\n", len(initLog))

	fmt.Println("=== COMPLETE EXECUTION LOG ===")
	for _, entry := range initLog {
		fmt.Println(entry)
	}

	fmt.Println("Program execution completed - all init functions ran before main")
}

// logInit records a package's initialization message in the global log
func logInit(packageName, message string) {
	initLog = append(initLog, fmt.Sprintf("[INIT] %s: %s", packageName, message))
}
