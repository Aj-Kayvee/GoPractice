package kayvee

import "fmt"

func Int() {
	number := []int{14, 17, 18, 20, 22}
	subset := number[1:3]

	subset[0] = 35

	fmt.Println(number)
}
