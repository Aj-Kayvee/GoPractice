package kayvee

import "fmt"

func Greet() {
	greeting := "Hello, world!" //assign string to greeting variable

	ptr := &greeting //creates pointer to the address of the variable (greeting)

	fmt.Printf("Greeting: ptr: %v\n", ptr)

	*ptr = "Hello, Go!" //assign new pointer value
	fmt.Println(greeting)
}

