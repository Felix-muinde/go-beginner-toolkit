# Go Beginner Toolkit

Welcome to the **Go Beginner Toolkit**! This project is designed to help beginners learn the Go programming language with simple, runnable examples.

---

## Project Overview

This toolkit contains beginner-friendly Go programs, including:

- Hello World
- Simple Calculator
- Loops
- Menu-based interaction
- JSON handling
- Minimal HTTP server

The goal is to help learners understand Go syntax, user input, loops, JSON processing, and server basics.

---

## System Requirements

- **OS:** Windows, macOS, Linux  
- **Tools:** VS Code (or any code editor), Go (1.25.4 or higher)  
- **Packages:** No external packages required for these examples  

---

## Installation & Setup

1. Install [Go](https://golang.org/dl/) for your OS.  
2. Verify installation in terminal:

```bash
go version


Minimal Working Examples
1. Hello World (main.go)
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go Beginner Toolkit!")
}


Run:

go run main.go

2. Calculator (calculator.go)
package main

import "fmt"

func main() {
    var num1, num2 float64
    fmt.Print("Enter the first number: ")
    fmt.Scanln(&num1)
    fmt.Print("Enter the second number: ")
    fmt.Scanln(&num2)
    sum := num1 + num2
    fmt.Println("The sum of the two numbers is:", sum)
}


Run:

go run calculator.go

3. Loops Example (loop_example.go)
package main

import "fmt"

func main() {
    for i := 1; i <= 5; i++ {
        fmt.Println("Iteration number:", i)
    }
}


Run:

go run loop_example.go

4. Menu Example (menu.go)
package main

import "fmt"

func main() {
    fmt.Println("Select an option:")
    fmt.Println("1. Say Hello")
    fmt.Println("2. Add two numbers")

    var choice int
    fmt.Scanln(&choice)

    switch choice {
    case 1:
        fmt.Println("Hello!")
    case 2:
        fmt.Println("Please run calculator.go for addition.")
    default:
        fmt.Println("Invalid choice")
    }
}


Run:

go run menu.go

5. JSON API Example (json_api.go)
package main

import (
    "encoding/json"
    "fmt"
)

func main() {
    type Person struct {
        Name string `json:"name"`
        Age  int    `json:"age"`
    }

    p := Person{Name: "Felix", Age: 21}
    data, _ := json.Marshal(p)
    fmt.Println(string(data))
}


Run:

go run json_api.go

6. Minimal HTTP Server (server.go)
package main

import (
    "fmt"
    "net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello from Go server!")
}

func main() {
    http.HandleFunc("/", handler)
    fmt.Println("Server running on http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}


Run:

go run server.go

AI Prompt Journal

Prompt: “Give me a step-by-step guide to install Go on Windows and run Hello World.”

AI helped with installation instructions, PATH setup, and Hello World code.

Prompt: “Create beginner-friendly Go examples like calculator, loops, and JSON handling.”

AI provided code snippets and explanations for all examples included here.

Common Issues & Fixes

Go not recognized: Add Go bin folder to system PATH.

Input errors: Remember to use & with fmt.Scanln for variables.

Type mismatch: Ensure variables in arithmetic operations have the same type (float64).

References

Go Official Website

Go Documentation

A Tour of Go

freeCodeCamp Go Tutorial

License

This project is licensed under the MIT License – you are free to use, modify, and distribute it for learning purposes.


---

If you want, I can **also create a `.gitignore`** for your Go project so that compiled binaries or temporary files don’t get pushed to GitHub.  

Do you want me to do that next?
