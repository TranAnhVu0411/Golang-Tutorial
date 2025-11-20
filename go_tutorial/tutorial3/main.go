package main

import (
	"errors"
	"fmt"
)

func main() {
	printMe()
	var variable string = "Let's learn GO"
	printMeWithParam(variable)
	var result int = intDivision(6, 4)
	fmt.Println(result)
	var result1, remainder1 int = intDivisionDetail(6, 4)
	fmt.Printf("The result of integer division is %v with remainder %v\n", result1, remainder1)
	var result2, remainder2, err = intDivisionErrorHandler(6, 0)
	if err != nil {
		fmt.Println(err.Error())
	} else if remainder2 == 0 {
		fmt.Printf("The result of integer division is %v\n", result2)
	} else {
		fmt.Printf("The result of integer division is %v with remainder %v\n", result2, remainder2)
	}
	// Can use swtich statement instead of if/else statement
	switch {
	case err != nil:
		fmt.Println(err.Error())
	case remainder2 == 0:
		fmt.Printf("The result of integer division is %v\n", result2)
	default:
		fmt.Printf("The result of integer division is %v with remainder %v\n", result2, remainder2)
	}
	// Conditional switch statement
	switch remainder2 {
	case 0:
		fmt.Println("The division is exact")
	case 1, 2:
		fmt.Println("The division is almost exact")
	default:
		fmt.Println("The division no way exact")
	}
}

// No return value
func printMe() {
	fmt.Println("Hello world")
}

func printMeWithParam(printValue string) {
	fmt.Println(printValue)
}

// With return value
func intDivision(numerator int, denominator int) int {
	var result int = numerator / denominator
	return result
}

// Return multiple value
func intDivisionDetail(numerator int, denominator int) (int, int) {
	var result int = numerator / denominator
	var remainder int = numerator % denominator
	return result, remainder
}

// Error handler
func intDivisionErrorHandler(numerator int, denominator int) (int, int, error) {
	var err error
	if denominator == 0 {
		err = errors.New("Cannot divide by 0")
		return 0, 0, err
	}
	var result int = numerator / denominator
	var remainder int = numerator % denominator
	return result, remainder, err // default value of err => nil
}
