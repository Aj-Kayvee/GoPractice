package kayvee

import "fmt"

func Iteration() {
	sum := 0

	for i := 1; i <= 20; i++ {
		if i%2 == 1 {
			continue
		}
		sum += i
	}
	fmt.Println("Total sum:", sum)
}

