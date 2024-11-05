package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"strconv"
)

func StdDev(data []byte) float64{
	myMean := Average(data)
	var mySum float64
	var myList []int
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		x, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error")
		}
		myList = append(myList, x)
	}
	for i, _ := range myList {
		mySum += math.Pow(float64(myList[i]-myMean), 2)
	}
	myResult := mySum / float64(len(myList))

	//fmt.Println("Standard Deviation: ", math.Sqrt(myResult))
	return math.Sqrt(myResult)
}
