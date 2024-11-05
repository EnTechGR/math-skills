package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
)

func Average(data []byte) int {
	var myResult int
	myCounter := 0
	mySum := 0
	scanner := bufio.NewScanner(bytes.NewReader(data))
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		x, err := strconv.Atoi(scanner.Text())
		if err != nil {
			fmt.Println("Error")
		}
		myCounter += 1
		mySum += x
	}
	myResult = mySum / myCounter
	//fmt.Println("Average: ",myResult)
	return int(myResult)
}
