package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Identifier struct {
	Name       string
	Type       string
	Visibility string
}

type Package struct {
	Name        string
	Identifiers []Identifier
}

// fixIdentifierName returns name with the case of its first letter
// matching the intended visibility.
func fixIdentifierName(name, visibility string) string {
	if name == "" {
		return name
	}

	first, size := utf8.DecodeRuneInString(name)
	switch visibility {
	case "public":
		first = unicode.ToUpper(first)
	case "private":
		first = unicode.ToLower(first)
	}
	return string(first) + name[size:]
}

// isExported reports whether name starts with a capital letter.
func isExported(name string) bool {
	first, _ := utf8.DecodeRuneInString(name)
	return unicode.IsUpper(first)
}

// parsePackages reads "pkg:id:type:visibility,id:type:visibility|pkg:..."
func parsePackages(input string) []Package {
	var packages []Package

	for _, definition := range strings.Split(input, "|") {
		// The first colon separates the package name from its identifiers.
		name, list, found := strings.Cut(definition, ":")
		if !found {
			continue
		}

		pkg := Package{Name: name}
		for _, entry := range strings.Split(list, ",") {
			parts := strings.Split(entry, ":")
			if len(parts) != 3 {
				continue
			}
			pkg.Identifiers = append(pkg.Identifiers, Identifier{
				Name:       parts[0],
				Type:       parts[1],
				Visibility: parts[2],
			})
		}
		packages = append(packages, pkg)
	}
	return packages
}

// findIdentifier returns the first package that declares name.
func findIdentifier(packages []Package, name string) (string, Identifier, bool) {
	for _, pkg := range packages {
		for _, id := range pkg.Identifiers {
			if id.Name == name {
				return pkg.Name, id, true
			}
		}
	}
	return "", Identifier{}, false
}

func main() {
	// Line 1 holds the package definitions, line 2 the access attempts.
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	packageInput := strings.TrimSpace(scanner.Text())
	scanner.Scan()
	accessInput := strings.TrimSpace(scanner.Text())

	packages := parsePackages(packageInput)
	totalIdentifiers, fixes := 0, 0

	fmt.Println("=== PACKAGE VISIBILITY ANALYSIS ===")
	for _, pkg := range packages {
		fmt.Printf("Package: %s\n", pkg.Name)
		for _, id := range pkg.Identifiers {
			totalIdentifiers++
			fixed := fixIdentifierName(id.Name, id.Visibility)
			if fixed != id.Name {
				fixes++
				fmt.Printf("- %s (%s) -> %s (visibility: %s)\n", id.Name, id.Type, fixed, id.Visibility)
			} else {
				fmt.Printf("- %s (%s) (visibility: %s) ✓\n", id.Name, id.Type, id.Visibility)
			}
		}
	}

	attempts, allowed, denied := 0, 0, 0

	fmt.Println("=== ACCESS VALIDATION ===")
	for _, attempt := range strings.Split(accessInput, ",") {
		accessor, name, found := strings.Cut(attempt, ".")
		if !found {
			continue
		}
		attempts++

		target, id, exists := findIdentifier(packages, name)
		if !exists {
			denied++
			fmt.Printf("%s accessing unknown.%s: ✗ NOT FOUND\n", accessor, name)
			continue
		}

		fixed := fixIdentifierName(id.Name, id.Visibility)
		if isExported(fixed) {
			allowed++
			fmt.Printf("%s accessing %s.%s: ✓ ALLOWED (exported)\n", accessor, target, fixed)
		} else {
			denied++
			fmt.Printf("%s accessing %s.%s: ✗ DENIED (unexported)\n", accessor, target, fixed)
		}
	}

	fmt.Println("=== SUMMARY ===")
	fmt.Printf("Total packages analyzed: %d\n", len(packages))
	fmt.Printf("Total identifiers processed: %d\n", totalIdentifiers)
	fmt.Printf("Identifiers requiring fixes: %d\n", fixes)
	fmt.Printf("Access attempts: %d\n", attempts)
	fmt.Printf("Allowed accesses: %d\n", allowed)
	fmt.Printf("Denied accesses: %d\n", denied)

	if fixes > 0 {
		fmt.Println("Recommendation: Fix identifier naming to follow Go conventions")
	} else {
		fmt.Println("All identifiers follow proper Go naming conventions")
	}
}
