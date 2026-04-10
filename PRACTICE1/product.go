package kayvee

import "fmt"

type Product struct {
	Name  string
	Price float64
	Stock int
}

func ApplyDiscount(actualPrice float64) float64{
	 discount := 10; 
     pricededuction := (discount * int(actualPrice))/100
     newPrice := actualPrice - float64(pricededuction)
	 return float64(newPrice)
}

func Point() {
	P := Product{Name: "Moses", Price: 34.88, Stock: 15}
	updatedPrice := ApplyDiscount(P.Price)
	fmt.Printf("Products:#%.2f", updatedPrice)
	fmt.Println()
}

