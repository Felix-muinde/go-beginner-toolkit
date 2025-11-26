package main

import "fmt"

func main() {
    // Declare variables for user input
    var num1, num2 float64

    // Ask the user for the first number
    fmt.Print("Enter the first number: ")
    fmt.Scanln(&num1)

    // Ask the user for the second number
    fmt.Print("Enter the second number: ")
    fmt.Scanln(&num2)

    // Calculate the sum
    sum := num1 + num2

    // Display the result
    fmt.Println("The sum of the two numbers is:", sum)
}
