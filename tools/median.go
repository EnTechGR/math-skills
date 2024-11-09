package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"strconv"
)

func Median(data []byte) int {
	var myList []int
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Split(bufio.ScanWords)

	// Populate the list with integers
	for scanner.Scan() {
		x, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error parsing integer:", err)
			return -1 // Error in parsing
		}
		myList = append(myList, x)
	}

	// Bubble Sort (to keep your sorting method)
	var i int
	for i = 0; i < len(myList)-1; i++ {
		for j := 0; j < len(myList)-i-1; j++ {
			if myList[j] > myList[j+1] {
				myList[j], myList[j+1] = myList[j+1], myList[j]
			}
		}
	}

	// Calculate median
	myInd := len(myList)
	var myResult int
	if myInd%2 == 0 {
		// If even, take the average of the two middle elements
		middle1 := myList[myInd/2-1]
		middle2 := myList[myInd/2]

		// Calculate average as float64 and round it to the nearest integer
		myResult = int(math.Round(float64(middle1+middle2) / 2.0))
	} else {
		// If odd, return the middle element
		myResult = myList[myInd/2]
	}

	// Return the median
	return myResult
}
