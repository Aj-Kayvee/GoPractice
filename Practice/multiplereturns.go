package kayvee

import "fmt"

func performMath(x, y int) (int, int, int) {
	x = 10
	y = 2

	sum := x + y
	diff := x - y
	product := x * y
	return sum, diff, product

}

func main() {
	s, d, p := performMath(10, 2)
	fmt.Printf("Sum: %d, Diff: %d, Product: %d\n", s, d, p)
}
