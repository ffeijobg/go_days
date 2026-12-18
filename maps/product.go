package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Product struct {
	Price    float64
	Quantity int
}

func main() {
	var numProductsStr, productDataStr, operationsStr string
	fmt.Scanln(&numProductsStr)
	fmt.Scanln(&productDataStr)
	fmt.Scanln(&operationsStr)

	products := make(map[string]*Product)
	order := []string{} // keeps input order; map iteration is random

	// Parse "name:price:quantity,..."
	if strings.TrimSpace(productDataStr) != "" {
		for _, entry := range strings.Split(productDataStr, ",") {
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
			if _, exists := products[name]; !exists {
				order = append(order, name)
			}
			products[name] = &Product{Price: price, Quantity: qty}
		}
	}

	display := func(header string) {
		fmt.Println(header)
		for _, name := range order {
			p := products[name]
			fmt.Printf("%s: $%.2f (Stock: %d)\n", name, p.Price, p.Quantity)
		}
	}

	display("Initial Inventory:")

	// Parse "operation:product:value,..."
	if strings.TrimSpace(operationsStr) != "" {
		for _, op := range strings.Split(operationsStr, ",") {
			parts := strings.Split(op, ":")
			if len(parts) != 3 {
				continue
			}
			kind := strings.TrimSpace(parts[0])
			name := strings.TrimSpace(parts[1])
			value := strings.TrimSpace(parts[2])

			p, ok := products[name] // pointer: changes persist without reassigning
			if !ok {
				continue
			}

			switch kind {
			case "price":
				v, err := strconv.ParseFloat(value, 64)
				if err != nil {
					continue
				}
				p.Price = v
				fmt.Printf("Updated %s: price changed to %.2f\n", name, v)
			case "quantity":
				v, err := strconv.Atoi(value)
				if err != nil {
					continue
				}
				p.Quantity = v
				fmt.Printf("Updated %s: quantity changed to %d\n", name, v)
			}
		}
	}

	display("Updated Inventory:")

	total := 0.0
	for _, name := range order {
		p := products[name]
		total += p.Price * float64(p.Quantity)
	}
	fmt.Printf("Total Inventory Value: $%.2f\n", total)
}
