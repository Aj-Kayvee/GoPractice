package kayvee

import "fmt"

func Discount() {
	var purchaseAmount float32 = 120.0

	if purchaseAmount >= 100.0 {
		fmt.Println("apply a 10% discount")
	} else {
		if purchaseAmount == 50.0 && purchaseAmount <= 99.99 {
			fmt.Println("apply a 5% discount")
		}
	}
	fmt.Println("no discount is applied")
}
