package kayvee

import "fmt"

func Swap() {
	a := 10 // assig interger value to a variable
	b := 15 // assig interger value to b variable

	ptr1 := &a // create pointer to the address of a
	ptr2 := &b // create pointer to the address of b
	fmt.Printf("swap: ptr1: %v, ptr2: %v\n", ptr1, ptr2)

	*ptr1 = 15
	*ptr2 = 10

	fmt.Println(a, b)
}
