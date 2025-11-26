package main

import "fmt"

func main() {
	fmt.Println("Choose an option:")
	fmt.Println("1. Say Hello")
	fmt.Println("2. Add two numbers")

	var choice int
	fmt.Print("Enter your choice: ")
	fmt.Scanln(&choice)

	if choice == 1 {
		fmt.Println("Hello there!")
	} else if choice == 2 {
		var a, b int
		fmt.Print("Enter first number: ")
		fmt.Scanln(&a)
		fmt.Print("Enter second number: ")
		fmt.Scanln(&b)
		fmt.Println("Sum:", a+b)
	} else {
		fmt.Println("Invalid choice")
	}
}
