package kayvee

import "fmt"

// import "fmt"

func CountFruits(fruits []string) map[string]int {
	counts := make(map[string]int, len(fruits))
	for _, name := range fruits {
		counts[name]++

	}

	for name, count := range counts {
		fmt.Printf("%s: %d ", name, count)
		print(" ")
	}
	fmt.Println()

	return counts
}

func Fruits() {
	fruits := []string{"apple", "banana", "orange", "apple"}

	result := CountFruits(fruits)
	// CountFruits(fruits)
	fmt.Println(result)

	fruit, exists := result["mango"]

	fmt.Println("value:", fruit)
	fmt.Println("Exist:", exists)

	if exists {
		fmt.Println("mango listed as fruits")
	} else {
		fmt.Println("mango not listed asfruits")
	}
}
