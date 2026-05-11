package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"math"
)

func main() {

	reader := bufio.NewReader(os.Stdin)

	printBanner()

	for{
		printMenu()

		choice, err := readMenuChoice(reader)
		if err != nil {
			fmt.Println(" Invalid Input ", err)
			fmt.Println()
			continue
		}

		if choice == 8 {
			fmt.Println("Exiting the calculator. Goodbye!")
			return
		}

		if choice == 7{
			handleSquareRoot(reader)
			continue
		}

		handleBinaryOperation(reader, choice)
	}
}



func printBanner(){
    fmt.Println("╔══════════════════════════════════╗")
    fmt.Println("║      Go Calculator CLI v1.0      ║")
    fmt.Println("║   Built while learning Go @ RUET ║")
    fmt.Println("╚══════════════════════════════════╝")
	fmt.Println()
}

func printMenu(){
    fmt.Println("┌──────────────────────────────────┐")
    fmt.Println("│           SELECT OPERATION        │")
    fmt.Println("├──────────────────────────────────┤")
    fmt.Println("│  1. Addition       (a + b)        │")
    fmt.Println("│  2. Subtraction    (a - b)        │")
    fmt.Println("│  3. Multiplication (a × b)        │")
    fmt.Println("│  4. Division       (a ÷ b)        │")
    fmt.Println("│  5. Modulus        (a % b)        │")
    fmt.Println("│  6. Power          (a ^ b)        │")
    fmt.Println("│  7. Square Root    (√a)           │")
    fmt.Println("│  8. Exit                          │")
    fmt.Println("└──────────────────────────────────┘")
}

func readMenuChoice(reader *bufio.Reader) (int, error) {
	fmt.Print("Enter your choice (1-8): ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return 0, fmt.Errorf("Failed to read input : %w", err)
	}
	input = strings.TrimSpace(input)

	choice, err := strconv.Atoi(input)
	if err != nil || choice < 1 || choice > 8 {
		return 0, fmt.Errorf("Invalid choice, please enter a number between 1 and 8")
	}

	if choice < 1 || choice > 8 {
		return 0, fmt.Errorf("Invalid choice, please enter a number between 1 and 8")
	}

	return choice, nil
}


func readFloat(reader *bufio.Reader, prompt string) (float64, error) {
	fmt.Print(prompt)
	input, err := reader.ReadString('\n')

	if err != nil {
		return 0, fmt.Errorf("Failed to read input : %w", err)
	}
	input = strings.TrimSpace(input)

	value, err := strconv.ParseFloat(input, 64)

	if err != nil {
		return 0, fmt.Errorf("Invalid number : %w", err)
	}
	return value, nil
}



func handleBinaryOperation(reader *bufio.Reader, choice int) {
	a, err := readFloat(reader, "Enter first number (a): ")
	if err != nil {
		fmt.Println(" Invalid Input ", err)
		fmt.Println()
		return
	}

	b, err := readFloat(reader, "Enter second number (b): ")
	if err != nil {
		fmt.Println(" Invalid Input ", err)
		fmt.Println()
		return
	}

	var result float64
	var operationName string
	var symbol string 

	switch choice {
	case 1:
		result = a + b
		operationName = "Addition"
		symbol = "+"
	case 2:
		result = a - b
		operationName = "Subtraction"
		symbol = "-"
	case 3:
		result = a * b
		operationName = "Multiplication"
		symbol = "×"
	case 4:
		if b == 0 {
			fmt.Println("Error: Division by zero is not allowed.")
			fmt.Println()
			return
		}
		result = a / b
		operationName = "Division"
		symbol = "÷"
	case 5:
		if b == 0 {
			fmt.Println("Error: Modulus by zero is not allowed.")
			fmt.Println()
			return
		}
		result = float64(int(a) % int(b))
		operationName = "Modulus"
		symbol = "%"
	case 6:
		result = pow(a, b)
		operationName = "Power"
		symbol = "^"
	}

    fmt.Println()
    fmt.Println("┌────────────────────────────────────┐")
    fmt.Printf( "│  %-12s  %.4g %s %.4g = %-8.6g │\n",
        operationName, a, symbol, b, result)
    fmt.Println("└────────────────────────────────────┘")
    fmt.Println()
}

func handleSquareRoot(reader *bufio.Reader) {
	a, err := readFloat(reader, "Enter a number (a): ")
	if err != nil {
		fmt.Println(" Invalid Input ", err)
		fmt.Println()
		return
	}

	if a < 0 {
		fmt.Println("Error: Square root of a negative number is not allowed.")
		fmt.Println()
		return
	}

	result := math.Sqrt(a)
	fmt.Println()
    fmt.Println("┌────────────────────────────────────┐")
    fmt.Printf( "│  Square Root    √%.4g = %-12.6g │\n", a, result)
    fmt.Println("└────────────────────────────────────┘")
    fmt.Println()
}

func pow(base, exponent float64) float64 {
	result := 1.0
	for i := 0; i < int(exponent); i++ {
		result *= base
	}
	return result
}