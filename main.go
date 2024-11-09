package main

import (
	"fmt"
	"math-skills/tools"
	"os"
	"log"
)

func main() {
	// Check for correct number of arguments
	if len(os.Args) < 2 {
		log.Fatal("Please provide a file path as an argument.")
	}

	// Read the file content
	myData, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatalf("Error reading file: %v\n", err)
	}

	// Call the Average function and print result
	average := tools.Average(myData)
	fmt.Println("Average:", average)

	// Call the Median function and print result
	median := tools.Median(myData)
	fmt.Println("Median:", median)

	// Call the Variance function and print result
	variance := tools.Variance(myData)
	fmt.Println("Variance:", variance)

	// Call the Standard Deviation function and print result
	stdDev := tools.StdDev(myData)
	fmt.Println("Standard Deviation:", stdDev)
}
