package mathutils

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// TODO: Create your mathutils package functions here
// Since we can't use separate files, define the functions directly
// These would normally be in a separate package file

func Add(a, b int) int{ //returns the sum of a and b
    return a+b
}
Subtract(a, b int) int{ //returns a minus b
    return a-b
}
Multiply(a, b int) int{ //returns the product of a and b
    return a*b
}
Divide(a, b int) int{ //returns a divided by b (integer division)
    return a/b
}

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	functionDefs := scanner.Text()

	scanner.Scan()
	calcRequests := scanner.Text()

	// TODO: Write your code below
	// 1. Define Add, Subtract, Multiply, Divide functions (simulating mathutils package)
	// 2. Parse functionDefs: split by '|' to get each definition, then split each by ':'
	//    Format: FuncName:param1,param2:operation  (e.g. "Add:5,3:addition")
	// 3. Display package information and available functions
    fmt.Println("=== MATHUTILS PACKAGE DEMO ===")
	
	// 4. Parse calcRequests (split by '|'), perform calculations
	// 5. Display results and summary statistics

	// Suppress unused variable warnings
	_ = functionDefs
	_ = calcRequests
	_ = fmt.Sprintf
	_ = strconv.Atoi
	_ = strings.Split

	// Remember to output the required format as specified in the challenge
}