package main

import "fmt"

func main() {
	var productName string
	var price int
	var quantity int
	isAvailable := true
	var rating float64
	fmt.Print("Enter product name: ")
	_, err := fmt.Scan(&productName)
	if err != nil {
		fmt.Println("Invalid input:", err)
		return
	}
	fmt.Print("Enter product price: ")
	_, err = fmt.Scan(&price)
	if err != nil {
		fmt.Println("Invalid input:", err)
		return
	}
	if price <= 0 {
		fmt.Println("Price must be positive")
		return
	}
	fmt.Print("Enter quantity: ")
	_, err = fmt.Scan(&quantity)
	if err != nil {
		fmt.Println("Invalid input:", err)
		return
	}
	if quantity <= 0 {
		fmt.Println("Quantity must be positive")
		return
	}
	fmt.Print("Enter rating: ")
	_, err = fmt.Scan(&rating)
	if err != nil {
		fmt.Println("Invalid input:", err)
		return
	}
	if rating < 0 || rating > 5 {
		fmt.Println("Rating must be in the range from 0 to 5")
		return
	}
	totalCost := price * quantity
	fmt.Println("=== PRODUCT CARD ===")
	fmt.Printf("Name: %s\n", productName)
	fmt.Printf("Price: %d\n", price)
	fmt.Printf("Quantity: %d\n", quantity)
	fmt.Printf("Available: %t\n", isAvailable)
	fmt.Printf("Rating: %.1f\n", rating)
	fmt.Printf("Total Cost: %d\n", totalCost)
}
