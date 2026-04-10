package kayvee

import (
	"fmt"
)

func Operators() {
	var temperatureCelsuis float32 = 27.5
	convertedTemperature := (27.5 * 9 / 5) + 32
	fmt.Printf("Tempearture Celsuis (%T): %.2f -> convertedTemperature %T: %.2f  ", temperatureCelsuis, temperatureCelsuis, convertedTemperature, convertedTemperature)

	weight := 62   // weight is in kilogram
	height := 1.62 // height is in meters
	bodyMassIndex := 62 / (1.62 * 1.62)

	fmt.Printf("Body Mass Index %T: %.2f -> bodyMassIndex %T: %.2f", weight, height, bodyMassIndex, bodyMassIndex)

	var P int = 4500
	var R int = 7
	var T int = 2

	simpleInterest := (P * R * T) / 100
	fmt.Println("simple Interest:", simpleInterest)

}
