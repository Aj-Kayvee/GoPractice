package kayvee

import "fmt"

func CelsuisToFarenheit(celsuis float64) float64 {
	var C float64 = 33.6
	F := float64(C*9/5 + 32)
	fmt.Println(F)

	return F

}

// var temperatureCelsuis float32 = 25.5
// convert temperatureCelsuis to Float64
//convertedFloat := float64(temperatureCelsuis*1.8 + 32)
//fmt.Printf("temperatureCelsuis (Type: %T) %f -> convertedFloat (Type: %T) %f\n", temperatureCelsuis, temperatureCelsuis, convertedFloat, convertedFloat)
