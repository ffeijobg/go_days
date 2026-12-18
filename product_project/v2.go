package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// TODO: Define the Product struct here
type Product struct {
	Price    float64
	Quantity int
}

func checkStock(inventory map[string]Product, name string) (int, error) {
	if value, exists := inventory[name]; exists {
		return value.Quantity, nil
	} else {
		return 0, errors.New("product not found: " + name)
	}
}

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	//scanner.Scan()
	//storeInfo := scanner.Text()

	scanner.Scan()
	productData := scanner.Text()

	scanner.Scan()
	stockData := scanner.Text()

	// TODO: Write your code below
	// 3. Create inventory map
	inventory := make(map[string]Product)
	order := []string{}   // keeps input order; map iteration is random
	missing := []string{} // keeps missing product list
	found := []string{}   // keeps found product list

	// 2. Parse product data (split by comma, then by colon for each product)
	// 4. Convert strings to appropriate types and populate inventory
	if strings.TrimSpace(productData) != "" {
		for _, entry := range strings.Split(productData, ",") {
			parts := strings.Split(entry, ":")
			if len(parts) != 3 {
				continue
			}
			name := strings.TrimSpace(parts[0])
			price, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
			if err != nil {
				continue
			}
			qty, err := strconv.Atoi(strings.TrimSpace(parts[2]))
			if err != nil {
				continue
			}
			if _, exists := inventory[name]; !exists {
				order = append(order, name)
			}
			inventory[name] = Product{Price: price, Quantity: qty}
		}
	}

	// 1. Parse store information (split by comma, check length)
	// 5. Display store information
	// if strings.TrimSpace(storeInfo) != "" {
	// 	parts := strings.Split(storeInfo, ",")
	// 	if len(parts) != 2 {
	// 		return
	// 	}
	// 	fmt.Printf("=== %s Inventory System ===\n", parts[0])
	// 	fmt.Printf("Location: %s\n", parts[1])
	// 	fmt.Printf("Inventory initialized with %d products\n", len(inventory))
	// }

	// 6. Display current inventory (sorted alphabetically)
	// sort.Strings(order)
	// display := func(header string) {
	// 	fmt.Println(header)
	// 	for _, name := range order {
	// 		p := inventory[name]
	// 		fmt.Printf("- %s: $%.2f (Stock: %d)\n", name, p.Price, p.Quantity)
	// 	}
	// }

	// 7. Calculate and display inventory statistics
	// display("Current Inventory:")
	// total_value := 0.0
	// total_quantity := 0
	// for _, name := range order {
	// 	p := inventory[name]
	// 	total_value += p.Price * float64(p.Quantity)
	// 	total_quantity += p.Quantity
	// }

	total_stock := 0
	fmt.Println("Stock Check Results:")
	if strings.TrimSpace(stockData) != "" {
		for _, entry := range strings.Split(stockData, ",") {
			entry = strings.TrimSpace(entry)
			stockQuantity, err := checkStock(inventory, entry)
			if err != nil {
				fmt.Printf("%s: Error - %s\n", entry, err)
				missing = append(missing, entry)
			} else {
				fmt.Printf("%s: %d units in stock\n", entry, stockQuantity)
				found = append(found, entry)
				total_stock += stockQuantity
			}
		}
	}

	// fmt.Println("Inventory Statistics:")
	// fmt.Printf("Total Products: %d\n", len(inventory))
	// fmt.Printf("Total Items in Stock: %d\n", total_quantity)
	// fmt.Printf("Total Inventory Value: $%.2f\n", total_value)
	// // 8. Display system status
	// fmt.Println("System Status: Ready")
	// fmt.Println("Inventory management system initialized successfully")

	fmt.Println("Check Summary:")
	fmt.Printf("Products checked: %d\n", len(found)+len(missing))
	fmt.Printf("Products found: %d\n", len(found))
	fmt.Printf("Products not found: %d\n", len(missing))
	fmt.Printf("Total stock for found products: %d units\n", total_stock)

	if len(missing) > 0 {
		fmt.Printf("Missing products: %s\n", strings.Join(missing, ","))
	} else {
		fmt.Println("All requested products are available")
	}

}
