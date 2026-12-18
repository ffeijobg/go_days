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

// checkStock returns the quantity held for a product.
func checkStock(inventory map[string]Product, name string) (int, error) {
	if product, exists := inventory[name]; exists {
		return product.Quantity, nil
	}
	return 0, errors.New("product not found")
}

// addNewItem adds a product that is not in the inventory yet.
func addNewItem(inventory map[string]Product, name string, price float64, quantity int) error {
	// checkStock returns a nil error when the product IS found
	if _, err := checkStock(inventory, name); err == nil {
		return errors.New("product already exists")
	}
	inventory[name] = Product{Price: price, Quantity: quantity}
	return nil
}

// updateStock applies a positive or negative change to an existing product.
// The inventory is left untouched when an error is returned.
func updateStock(inventory map[string]Product, name string, change int) error {
	product, exists := inventory[name]
	if !exists {
		return errors.New("product not found")
	}
	if product.Quantity+change < 0 {
		return errors.New("insufficient stock")
	}
	product.Quantity += change
	inventory[name] = product
	return nil
}

// sortedNames returns the product names in alphabetical order.
func sortedNames(inventory map[string]Product) []string {
	names := make([]string, 0, len(inventory))
	for name := range inventory {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// inventoryTotals returns the number of items in stock and their total value.
func inventoryTotals(inventory map[string]Product) (int, float64) {
	items := 0
	value := 0.0
	// Sorted order keeps the floating point sum the same on every run
	for _, name := range sortedNames(inventory) {
		p := inventory[name]
		items += p.Quantity
		value += p.Price * float64(p.Quantity)
	}
	return items, value
}

// generateReport prints a "low" or "full" report.
func generateReport(inventory map[string]Product, report string, threshold int) error {
	switch report {
	case "low":
		fmt.Println("=== LOW REPORT ===")
		fmt.Printf("Products with stock below %d:\n", threshold)
		for _, name := range sortedNames(inventory) {
			p := inventory[name]
			if p.Quantity < threshold {
				fmt.Printf("- %s: %d units (Price: $%.2f)\n", name, p.Quantity, p.Price)
			}
		}
	case "full":
		fmt.Println("=== FULL REPORT ===")
		fmt.Printf("Complete inventory (minimum threshold: %d):\n", threshold)
		for _, name := range sortedNames(inventory) {
			p := inventory[name]
			status := "[OK]"
			if p.Quantity < threshold {
				status = "[LOW STOCK]"
			}
			fmt.Printf("- %s: %d units @ $%.2f each %s\n", name, p.Quantity, p.Price, status)
		}
	default:
		return errors.New("unknown report type: " + report)
	}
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

// parseReport reads a "report_type,threshold" entry.
func parseReport(entry string) (string, int, bool) {
	parts := strings.Split(entry, ",")
	if len(parts) != 2 {
		return "", 0, false
	}
	threshold, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return "", 0, false
	}
	return strings.TrimSpace(parts[0]), threshold, true
}

func handleCheck(inventory map[string]Product, param string) {
	fmt.Println("--- STOCK CHECK ---")
	name := strings.TrimSpace(param)
	fmt.Printf("Checking stock for: %s\n", name)
	quantity, err := checkStock(inventory, name)
	if err != nil {
		fmt.Println("Product not found in inventory")
		return
	}
	fmt.Printf("Stock level: %d units\n", quantity)
}

func handleAdd(inventory map[string]Product, param string) {
	fmt.Println("--- ADD ITEM ---")
	name, product, ok := parseProduct(param)
	if !ok {
		fmt.Println("Failed to add product: invalid product format")
		return
	}
	fmt.Printf("Adding new product: %s\n", name)
	if err := addNewItem(inventory, name, product.Price, product.Quantity); err != nil {
		fmt.Printf("Failed to add product: %v\n", err)
		return
	}
	fmt.Println("Product added successfully")
}

func handleUpdate(inventory map[string]Product, param string) {
	fmt.Println("--- UPDATE STOCK ---")
	name, change, ok := parseUpdate(param)
	if !ok {
		fmt.Println("Update failed: invalid update format")
		return
	}
	fmt.Printf("Updating stock for: %s\n", name)
	if err := updateStock(inventory, name, change); err != nil {
		fmt.Printf("Update failed: %v\n", err)
		return
	}
	if change < 0 {
		fmt.Printf("Removed %d units. New stock: %d\n", -change, inventory[name].Quantity)
		return
	}
	fmt.Printf("Added %d units. New stock: %d\n", change, inventory[name].Quantity)
}

func handleReport(inventory map[string]Product, param string) {
	fmt.Println("--- GENERATE REPORT ---")
	report, threshold, ok := parseReport(param)
	if !ok {
		fmt.Println("Report failed: invalid report format")
		return
	}
	fmt.Printf("Generating %s report with threshold %d\n", report, threshold)
	if err := generateReport(inventory, report, threshold); err != nil {
		fmt.Println(err)
	}
}

func handleExit(inventory map[string]Product) {
	fmt.Println("--- SYSTEM EXIT ---")
	items, value := inventoryTotals(inventory)
	fmt.Println("Final inventory status:")
	fmt.Printf("Total products: %d\n", len(inventory))
	fmt.Printf("Total items: %d\n", items)
	fmt.Printf("Total value: $%.2f\n", value)
	fmt.Println("Session completed successfully")
	fmt.Println("Thank you for using the Inventory Management System")
}

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	productData := scanner.Text()

	scanner.Scan()
	operationData := scanner.Text()

	scanner.Scan()
	paramData := scanner.Text()

	inventory := make(map[string]Product)

	// Load the starting inventory
	for _, entry := range strings.Split(productData, ",") {
		if name, product, ok := parseProduct(entry); ok {
			inventory[name] = product
		}
	}

	fmt.Println("=== INVENTORY MANAGEMENT SYSTEM ===")
	fmt.Printf("System initialized with %d products\n", len(inventory))
	fmt.Println("Starting interactive session...")

	params := strings.Split(paramData, "|")
	for i, operation := range strings.Split(operationData, ",") {
		// "exit" usually has no parameter, so params can be shorter
		param := ""
		if i < len(params) {
			param = params[i]
		}

		switch strings.TrimSpace(operation) {
		case "check":
			handleCheck(inventory, param)
		case "add":
			handleAdd(inventory, param)
		case "update":
			handleUpdate(inventory, param)
		case "report":
			handleReport(inventory, param)
		case "exit":
			handleExit(inventory)
			return
		default:
			continue
		}
		fmt.Println("Operation completed. Continuing to next operation...")
	}
}
