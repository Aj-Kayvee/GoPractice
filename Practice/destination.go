package kayvee

import "fmt"

func Destination() {
	itemWeight := 12.5             // Weight in kilograms
	destination := "international" // "domestic" or "international"
	shippingCost := 0.0

	switch { // Tagless switch
	case itemWeight <= 5.0:
		if destination == "domestic" {
			shippingCost = 10.0
		} else if destination == "international" {
			shippingCost = 25.0
		}
	case itemWeight > 5.0 && itemWeight <= 10.0:
		if destination == "domestic" {
			shippingCost = 15.0
		} else if destination == "international" {
			shippingCost = 40.0
		}
	case itemWeight > 10.0:
		if destination == "domestic" {
			shippingCost = 25.0
		} else if destination == "international" {
			shippingCost = 60.0
		}
	default:
		fmt.Println("Could not calculate shipping cost.")
	}

	if shippingCost > 0 { // Check if a cost was assigned
		fmt.Printf("Item weight: %.1f kg, Destination: %s\n", itemWeight, destination)
		fmt.Printf("Calculated shipping cost: $%.2f\n", shippingCost)
	}
}
