package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"math"
)

func Average(data []byte) int {
	var mySum int
	myCounter := 0
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Split(bufio.ScanWords)

	// Read and sum the numbers
	for scanner.Scan() {
		x, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error parsing integer:", err)
			return 0 // Return 0 if there's an error
		}
		myCounter++
		mySum += x
	}

	// Avoid division by zero
	if myCounter == 0 {
		fmt.Println("Error: No data provided")
		return 0
	}

	// Round the average before returning as an int
	return int(math.Round(float64(mySum) / float64(myCounter)))
}
