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

func checkStock(inventory map[string]Product, name string) (int, error) {
	if value, exists := inventory[name]; exists {
		return value.Quantity, nil
	}
	return 0, errors.New("product not found: " + name)
}

func addNewItem(inventory map[string]Product, name string, price float64, quantity int) error {
	// checkStock returns a nil error when the product IS found
	if _, err := checkStock(inventory, name); err == nil {
		return errors.New("product already exists: " + name)
	}
	inventory[name] = Product{Price: price, Quantity: quantity}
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

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	productData := scanner.Text()

	scanner.Scan()
	stockData := scanner.Text()

	inventory := make(map[string]Product)
	order := []string{}    // product names, sorted before display
	rejected := []string{} // names that could not be added
	added := []string{}    // names added successfully

	// Load the starting inventory
	for _, entry := range strings.Split(productData, ",") {
		name, p, ok := parseProduct(entry)
		if !ok {
			continue
		}
		if _, exists := inventory[name]; !exists {
			order = append(order, name)
		}
		inventory[name] = p
	}

	// Add the new items
	fmt.Println("Adding New Items:")
	for _, entry := range strings.Split(stockData, ",") {
		name, p, ok := parseProduct(entry)
		if !ok {
			continue
		}
		if err := addNewItem(inventory, name, p.Price, p.Quantity); err != nil {
			fmt.Printf("%s: Failed to add - %v\n", name, err)
			rejected = append(rejected, name)
		} else {
			fmt.Printf("%s: Successfully added - $%.2f (Stock: %d)\n", name, p.Price, p.Quantity)
			added = append(added, name)
			order = append(order, name)
		}
	}

	fmt.Println("Addition Summary:")
	fmt.Printf("Items processed: %d\n", len(added)+len(rejected))
	fmt.Printf("Items added: %d\n", len(added))
	fmt.Printf("Items rejected: %d\n", len(rejected))

	// Updated inventory, alphabetical by name
	sort.Strings(order)
	totalValue := 0.0
	totalQuantity := 0
	fmt.Println("Updated Inventory:")
	for _, name := range order {
		p := inventory[name]
		fmt.Printf("- %s: $%.2f (Stock: %d)\n", name, p.Price, p.Quantity)
		totalValue += p.Price * float64(p.Quantity)
		totalQuantity += p.Quantity
	}

	fmt.Println("Final Inventory Statistics:")
	fmt.Printf("Total Products: %d\n", len(inventory))
	fmt.Printf("Total Items in Stock: %d\n", totalQuantity)
	fmt.Printf("Total Inventory Value: $%.2f\n", totalValue)

	if len(rejected) > 0 {
		fmt.Printf("Rejected products: %s\n", strings.Join(rejected, ","))
	} else {
		fmt.Println("All new products were added successfully")
	}
}
