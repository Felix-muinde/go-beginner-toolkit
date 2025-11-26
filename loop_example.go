package main

import "fmt"

func main() {
	// Create a slice (list) of fruits
	fruits := []string{"Mango", "Banana", "Apple", "Orange"}

	fmt.Println("List of fruits:")

	// Loop through each fruit and print
	for i, fruit := range fruits {
		fmt.Printf("%d. %s\n", i+1, fruit)
	}
}
