package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"strconv"
)

func Variance(data []byte) int {
	// Assuming Average() returns the mean as an int
	myMean := Average(data)
	if myMean == 0 {
		fmt.Println("Error calculating mean.")
		return -1 // Error, invalid mean
	}

	var mySum float64
	var myList []int
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Split(bufio.ScanWords)

	// Populate the list with integers
	for scanner.Scan() {
		x, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error parsing integer:", err)
			return -1 // Return error if parsing fails
		}
		myList = append(myList, x)
	}

	// Calculate variance: squared difference of each value from the mean
	for _, value := range myList {
		// Convert myMean to float64 for calculation, since math.Pow requires float64
		mySum += math.Pow(float64(value)-float64(myMean), 2)
	}

	// Variance formula: sum of squared differences / number of elements
	myResult := mySum / float64(len(myList))

	// Round the result to the nearest integer before returning
	return int(math.Round(myResult)) // Round to nearest integer
}
