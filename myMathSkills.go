package main

import (
	"math-skills/tools"
	"os"
)

func main() {
	myData, err := os.ReadFile(os.Args[1])
	if err != nil {
		os.Exit(1)
	}

	tools.Average(myData)

}
