package main

import (
	"bufio"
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

// value is the total worth of the stock held for a product.
func (p Product) value() float64 {
	return p.Price * float64(p.Quantity)
}

// generateReport prints the statistics, filtered list and analysis for the inventory.
// Nothing is printed when an error is returned.
func generateReport(inventory map[string]Product, report string, threshold float64) error {
	// Whole numbers print without decimals: 10, not 10.00
	limit := strconv.FormatFloat(threshold, 'f', -1, 64)

	var title, section string
	var include func(Product) bool
	switch report {
	case "full":
		title = "=== FULL INVENTORY REPORT ==="
		section = "All Products:"
		include = func(Product) bool { return true }
	case "low_stock":
		title = "=== LOW STOCK REPORT ==="
		section = fmt.Sprintf("Products with stock ≤ %s:", limit)
		include = func(p Product) bool { return float64(p.Quantity) <= threshold }
	case "high_value":
		title = "=== HIGH VALUE REPORT ==="
		section = fmt.Sprintf("Products with value ≥ $%.2f:", threshold)
		include = func(p Product) bool { return p.value() >= threshold }
	default:
		return fmt.Errorf("unknown report type: %q", report)
	}

	// Alphabetical by name, so that ties below go to the alphabetically first product
	names := make([]string, 0, len(inventory))
	for name := range inventory {
		names = append(names, name)
	}
	sort.Strings(names)

	totalQuantity := 0
	totalValue := 0.0
	for _, name := range names {
		p := inventory[name]
		totalQuantity += p.Quantity
		totalValue += p.value()
	}

	averagePrice := 0.0
	if totalQuantity > 0 {
		averagePrice = totalValue / float64(totalQuantity)
	}

	fmt.Println(title)
	fmt.Printf("Total Products: %d\n", len(names))
	fmt.Printf("Total Items in Stock: %d\n", totalQuantity)
	fmt.Printf("Total Inventory Value: $%.2f\n", totalValue)
	fmt.Printf("Average Product Price: $%.2f\n", averagePrice)

	// Filtered products
	shown := 0
	shownQuantity := 0
	shownValue := 0.0
	fmt.Println(section)
	for _, name := range names {
		p := inventory[name]
		if !include(p) {
			continue
		}
		fmt.Printf("- %s: $%.2f × %d = $%.2f\n", name, p.Price, p.Quantity, p.value())
		shown++
		shownQuantity += p.Quantity
		shownValue += p.value()
	}

	fmt.Println("Filtered Results:")
	fmt.Printf("Products shown: %d\n", shown)
	fmt.Printf("Items in filtered products: %d\n", shownQuantity)
	fmt.Printf("Value of filtered products: $%.2f\n", shownValue)

	// Analysis covers the whole inventory, not only the filtered products
	if len(names) > 0 {
		mostExpensive, leastExpensive := names[0], names[0]
		highestStock, lowestStock := names[0], names[0]
		for _, name := range names[1:] {
			p := inventory[name]
			// Strict comparisons keep the first name on a tie
			if p.Price > inventory[mostExpensive].Price {
				mostExpensive = name
			}
			if p.Price < inventory[leastExpensive].Price {
				leastExpensive = name
			}
			if p.Quantity > inventory[highestStock].Quantity {
				highestStock = name
			}
			if p.Quantity < inventory[lowestStock].Quantity {
				lowestStock = name
			}
		}

		fmt.Println("Price Analysis:")
		fmt.Printf("Most expensive: %s at $%.2f\n", mostExpensive, inventory[mostExpensive].Price)
		fmt.Printf("Least expensive: %s at $%.2f\n", leastExpensive, inventory[leastExpensive].Price)

		fmt.Println("Stock Analysis:")
		fmt.Printf("Highest stock: %s with %d units\n", highestStock, inventory[highestStock].Quantity)
		fmt.Printf("Lowest stock: %s with %d units\n", lowestStock, inventory[lowestStock].Quantity)
	}

	// Inventory health
	lowCount, highCount, highValueCount := 0, 0, 0
	for _, p := range inventory {
		if p.Quantity <= 5 {
			lowCount++
		}
		if p.Quantity > 20 {
			highCount++
		}
		if p.value() >= 500 {
			highValueCount++
		}
	}
	fmt.Printf("Low stock items (≤5): %d\n", lowCount)
	fmt.Printf("High stock items (>20): %d\n", highCount)
	fmt.Printf("High value items (≥$500): %d\n", highValueCount)

	fmt.Println("Report generated successfully")
	fmt.Printf("Threshold applied: %.2f\n", threshold)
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

// parseReport reads the "report_type,threshold_value" configuration.
func parseReport(config string) (string, float64, bool) {
	parts := strings.Split(config, ",")
	if len(parts) != 2 {
		return "", 0, false
	}
	threshold, err := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
	if err != nil {
		return "", 0, false
	}
	return strings.TrimSpace(parts[0]), threshold, true
}

func main() {
	// Read input using bufio.Scanner to handle spaces properly
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	productData := scanner.Text()

	scanner.Scan()
	reportData := scanner.Text()

	inventory := make(map[string]Product)

	// Load the starting inventory
	for _, entry := range strings.Split(productData, ",") {
		if name, product, ok := parseProduct(entry); ok {
			inventory[name] = product
		}
	}

	report, threshold, ok := parseReport(reportData)
	if !ok {
		fmt.Printf("Invalid report configuration: %q\n", reportData)
		return
	}

	if err := generateReport(inventory, report, threshold); err != nil {
		fmt.Println(err)
	}
}
