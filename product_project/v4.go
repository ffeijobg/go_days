package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Product struct {
	Price    float64
	Quantity int
}

// updateStock applies a positive or negative change to an existing product.
// The inventory is left untouched when an error is returned.
func updateStock(inventory map[string]Product, name string, change int) error {
	product, exists := inventory[name]
	if !exists {
		return errors.New("product not found: " + name)
	}
	if product.Quantity+change < 0 {
		// change is negative here, so -change is its absolute value
		return errors.New(fmt.Sprintf("insufficient stock: cannot reduce %s by %d, only %d available",
			name, -change, product.Quantity))
	}
	product.Quantity += change
	inventory[name] = product
	return nil
}

// parseProduct reads one "name:price:quantity" entry.
func parseProduct(entry string) (string, Product, bool) {
	parts := strings.Split(entry, ":")
	if len(parts) != 3 {
		return "", Product{}, false
	}
	price, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return "", Product{}, false
	}
	qty, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil {
		return "", Product{}, false
	}
	return strings.TrimSpace(parts[0]), Product{Price: price, Quantity: qty}, true
}

// parseUpdate reads one "name:change" entry.
func parseUpdate(entry string) (string, int, bool) {
	parts := strings.Split(entry, ":")
	if len(parts) != 2 {
		return "", 0, false
	}
	change, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return "", 0, false
	}
	return strings.TrimSpace(parts[0]), change, true
}

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	productData := scanner.Text()

	scanner.Scan()
	stockData := scanner.Text()

	inventory := make(map[string]Product)

	// Load the starting inventory
	for _, entry := range strings.Split(productData, ",") {
		if name, product, ok := parseProduct(entry); ok {
			inventory[name] = product
		}
	}

	// Apply the stock updates
	succeeded := 0
	failed := []string{} // names of products whose update failed

	fmt.Println("Processing Stock Updates:")
	for _, entry := range strings.Split(stockData, ",") {
		name, change, ok := parseUpdate(entry)
		if !ok {
			continue
		}

		if err := updateStock(inventory, name, change); err != nil {
			fmt.Printf("%s: Update failed - %v\n", name, err)
			failed = append(failed, name)
			continue
		}
		succeeded++

		stock := inventory[name].Quantity
		switch {
		case change > 0:
			fmt.Printf("%s: Added %d units - New stock: %d\n", name, change, stock)
		case change < 0:
			fmt.Printf("%s: Removed %d units - New stock: %d\n", name, -change, stock)
		default:
			fmt.Printf("%s: No change - Current stock: %d\n", name, stock)
		}
	}

	fmt.Println("Update Summary:")
	fmt.Printf("Updates processed: %d\n", succeeded+len(failed))
	fmt.Printf("Updates successful: %d\n", succeeded)
	fmt.Printf("Updates failed: %d\n", len(failed))

	// Updated inventory, alphabetical by name
	names := make([]string, 0, len(inventory))
	for name := range inventory {
		names = append(names, name)
	}
	sort.Strings(names)

	totalQuantity := 0
	totalValue := 0.0
	fmt.Println("Updated Inventory:")
	for _, name := range names {
		p := inventory[name]
		fmt.Printf("- %s: $%.2f (Stock: %d)\n", name, p.Price, p.Quantity)
		totalQuantity += p.Quantity
		totalValue += p.Price * float64(p.Quantity)
	}

	fmt.Println("Final Inventory Statistics:")
	fmt.Printf("Total Products: %d\n", len(inventory))
	fmt.Printf("Total Items in Stock: %d\n", totalQuantity)
	fmt.Printf("Total Inventory Value: $%.2f\n", totalValue)

	if len(failed) > 0 {
		fmt.Printf("Failed updates: %s\n", strings.Join(failed, ","))
	} else {
		fmt.Println("All stock updates were processed successfully")
	}
}
