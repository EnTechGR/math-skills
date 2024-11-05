package main

import (
	"fmt"
	"math-skills/tools"
	"os"
)

func main() {
	myData, err := os.ReadFile(os.Args[1])
	if err != nil {
		os.Exit(1)
	}

	fmt.Println("Average: ",tools.Average(myData))
	fmt.Println("Median: ",tools.Median(myData))
	fmt.Println("Variance: ",tools.Variance(myData))
	fmt.Println("Standard Deviation: ", tools.StdDev(myData))

}
