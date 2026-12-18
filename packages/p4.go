package main

import (
	"bufio"
	f "fmt"
	"os"
	c "strconv"
	s "strings"
)

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	aliasInput := scanner.Text()

	scanner.Scan()
	operationsInput := scanner.Text()

	// Parse alias definitions
	aliasDefinitions := s.Split(aliasInput, ",")

	// Parse operations
	operations := s.Split(operationsInput, "|")

	f.Println("=== PACKAGE ALIAS DEMONSTRATION ===")
	f.Println("Setting up package aliases:")

	// Go aliases are fixed at compile time (f, s, c), so the input names are only displayed
	names := map[string]string{}
	for _, def := range aliasDefinitions {
		parts := s.Split(def, ":")
		if len(parts) != 2 {
			continue
		}
		names[parts[0]] = parts[1]
		f.Printf("- %s aliased as '%s'\n", parts[0], parts[1])
	}

	f.Println("Performing operations using aliases:")

	total := 0
	var used []string
	markUsed := func(pkg string) {
		for _, u := range used {
			if u == names[pkg] {
				return
			}
		}
		used = append(used, names[pkg])
	}

	for _, op := range operations {
		parts := s.SplitN(op, ":", 2)
		if len(parts) != 2 {
			continue
		}
		kind, data := parts[0], parts[1]
		switch kind {
		case "print":
			f.Printf("%s.Println: %s\n", names["fmt"], data)
			markUsed("fmt")
		case "upper":
			f.Printf("%s.ToUpper: %s\n", names["strings"], s.ToUpper(data))
			markUsed("strings")
		case "lower":
			f.Printf("%s.ToLower: %s\n", names["strings"], s.ToLower(data))
			markUsed("strings")
		case "parse":
			n, _ := c.Atoi(data)
			f.Printf("%s.Atoi: %d\n", names["strconv"], n)
			markUsed("strconv")
		case "format":
			f.Printf("%s.Sprintf: %s\n", names["fmt"], f.Sprintf("Formatted -> %s", data))
			markUsed("fmt")
		default:
			continue
		}
		total++
	}

	f.Println("Operation Summary:")
	f.Printf("Total operations performed: %d\n", total)
	f.Printf("Packages used: %s\n", s.Join(used, ","))
	f.Println("Benefits demonstrated:")
	f.Println("- Shorter function calls using aliases")
	f.Println("- Improved code readability")
	f.Println("- Avoided potential naming conflicts")
	f.Println("Package aliasing demonstration completed successfully")
}
