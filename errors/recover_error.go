package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	// Read input
	var requestDetails string
	var serverConfig string
	fmt.Scanln(&requestDetails)
	fmt.Scanln(&serverConfig)

	// Parse request details
	requestParts := strings.Split(requestDetails, ",")
	endpoint := requestParts[0]
	method := requestParts[1]
	action := requestParts[2]

	// Parse server configuration
	configParts := strings.Split(serverConfig, ",")
	serverName := configParts[0]
	maxRequests, _ := strconv.Atoi(configParts[1])

	// Print server startup message
	fmt.Printf("Starting %s with max %d requests\n", serverName, maxRequests)

	// Call handleRequest function
	handleRequest(endpoint, method, action, serverName)

	// Print server status and summary
	fmt.Printf("Server %s is still running\n", serverName)
	fmt.Println("Server Summary:")
	fmt.Printf("Name: %s\n", serverName)
	fmt.Printf("Max Requests: %d\n", maxRequests)
	fmt.Printf("Last Request: %s %s\n", method, endpoint)
	fmt.Printf("Action Performed: %s\n", action)
	fmt.Println("Status: Operational")
}
