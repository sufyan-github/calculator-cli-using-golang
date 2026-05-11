package main

import "fmt"

func main() {
	printBanner()
	for{
		printMenu()

		fmt.Println("Enter your choice (1-8): ")

		var choice int 
		fmt.Scan(&choice)

		if choice == 8 {
			fmt.Println("Exiting the calculator. Goodbye!")
			break
		}

		fmt.Printf("You choose option %d -- logic coming soon . \n\n", choice)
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