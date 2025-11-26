package main

import (
	"fmt"
	"os"
)

func main() {
	// Create or overwrite a file called output.txt
	content := "This is a line written to a file using Go!"
	err := os.WriteFile("output.txt", []byte(content), 0644)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}

	// Read the content back from the file
	data, err := os.ReadFile("output.txt")
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	fmt.Println("File content:")
	fmt.Println(string(data))
}
