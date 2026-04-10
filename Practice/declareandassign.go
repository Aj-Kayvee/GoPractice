package kayvee

import (
	"fmt"
	"strconv"
)

func Temperature() {
	var itemCount int = 15
	var productCode string = "ABC-123"
	var isAvailableForShipping bool = true

	fmt.Printf("%v (Type: %T)\n", itemCount, itemCount)
	fmt.Printf("%v (Type: %T)\n", productCode, productCode)
	fmt.Printf("%v (Type: %T)\n", isAvailableForShipping, isAvailableForShipping)

	var temperatureCelsuis float32 = 25.5
	// convert temperatureCelsuis to Float64
	convertedFloat := float64(temperatureCelsuis*1.8 + 32)
	fmt.Printf("temperatureCelsuis (Type: %T) %f -> convertedFloat (Type: %T) %f\n", temperatureCelsuis, temperatureCelsuis, convertedFloat, convertedFloat)

	var numberOfUsers int = 33000
	var shortUsers int16 = int16(numberOfUsers)

	fmt.Printf("numberOfUsers (%T): %d -> int16 (%T): %d\n", numberOfUsers, numberOfUsers, shortUsers, shortUsers)

	// int and string conversion
	var userAgeInt string = "15"
	userAgeStr, err := strconv.Atoi(userAgeInt)
	if err != nil {
		fmt.Println("Error passing userAgeInt:", err)
	} else {
		fmt.Printf("userAgeStr (%T):%d -> userAgeInt (%T): %s\n", userAgeStr, userAgeStr, userAgeInt, userAgeInt)
		fmt.Printf("You are 15 years old.")
	}

	var hourlyRate float64 = 15.75
	var hoursWorked int = 40

	// calculate total pay
	totalPay := hourlyRate * float64(hoursWorked)
	fmt.Printf("calculated Total Pay: $%.2f\n", totalPay)

	// convert total pay from float64 to string
	convertedStr := strconv.Itoa(int(totalPay))
	fmt.Printf("Calculatedtotal (%T): %f -> convertedStr (%T): %s\n", totalPay, totalPay, convertedStr, convertedStr)
}
