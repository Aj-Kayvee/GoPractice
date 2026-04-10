package kayvee

import "fmt"

func Map() {

	Product := make(map[string]float64)

	Product["table"] = 105.99
	Product["chair"] = 55.99
	Product["iron"] = 40.99

	Product["chair"] = 70.99

	delete(Product, "table")

	fmt.Println(Product)


	
}
