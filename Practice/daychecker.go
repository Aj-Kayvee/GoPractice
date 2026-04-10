package kayvee

import (
	"fmt"
)

func Daychecker() {
	dayNum := 6

	switch dayNum {
	case 1:
		fmt.Println("It's weekday")
	case 2:
		fmt.Println("It's weekday")
	case 3:
		fmt.Println("It's weekday")
	case 4:
		fmt.Println("It's weekday")
	case 5:
		fmt.Println("It's weekday")
	case 6:
		fmt.Println("It's weekend")
	case 7:
		fmt.Println("It's weekend")
	default:
		fmt.Println("Invalid day number")
	}
}
