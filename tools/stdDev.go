package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"strconv"
)

func StdDev(data []byte) int {
	// Get the mean (average) from the data
	myMean := Average(data)

	// If Average returned 0 (due to error), we should return an error value
	if myMean == 0 {
		fmt.Println("Error calculating mean.")
		return -1
	}

	var mySum float64
	var myList []int
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Split(bufio.ScanWords)

	// Parse the data and populate the list
	for scanner.Scan() {
		x, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error parsing integer:", err)
			return -1 // Return error if parsing fails
		}
		myList = append(myList, x)
	}

	// Calculate the sum of squared differences from the mean
	for _, value := range myList {
		mySum += math.Pow(float64(value)-float64(myMean), 2)
	}

	// Calculate variance
	myResult := mySum / float64(len(myList))

	// Return the standard deviation (rounded to the nearest integer)
	return int(math.Round(math.Sqrt(myResult)))
}
