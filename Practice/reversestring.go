package kayvee

import "fmt"

func ReverseString() {
	revStr := "Go Programming"

	for i := len(revStr) - 1; i >= 0; i-- {
		fmt.Printf("%s", string(revStr[i]))
	}
	fmt.Println()

	countCharacter := "banana"
	targetCharacter := 'a'
	count := 0

	for index, value := range countCharacter {
		if value == targetCharacter {
			count++
		}
		fmt.Printf("Index: %d, Character: %c, Target: %c, current count: %d\n", index, value, targetCharacter, count)
	}
	fmt.Printf("The character '%c' appears %d times in the \"%s\"\n", targetCharacter, count, countCharacter)

	numberOfIntergers := []int{7, 3, 2, 4, 6, 8, 10}

	if len(numberOfIntergers) == 0 {
		fmt.Println("SLice is empty, cannot find smallest number")
		return
	}

	smallestNum := numberOfIntergers[0]

	for _, currentNum := range numberOfIntergers {
		if currentNum < smallestNum {
			smallestNum = currentNum
		}
	}
	fmt.Printf("smallest Number: %d\n", smallestNum)

	// Find the Smallest Number in a Slice: Create a slice of integers (e.g., []int{5, 2, 8, 1, 9, 3}).
	// Write a for loop that iterates through the slice and finds the smallest number.
	// Print the smallest number found. Hint: Initialize a variable with the first element
	// of the slice and compare it with subsequent elements.
}
