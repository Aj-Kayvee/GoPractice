package kayvee

import "fmt"

func Loop() {
	prices := []int{150, 500, 1000}

	for _, i := range prices {
		fmt.Println(i)
	}
	fmt.Println("---End---")
}
