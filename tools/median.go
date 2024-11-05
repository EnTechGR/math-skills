package tools

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
)

func Median(data []byte) int{
	//var myResult []int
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
	var i = 0
	for i<len(myList)-1 {
		if myList[i]>myList[i+1] {
			myList[i], myList[i+1]=myList[i+1],myList[i]
		}
		i++
	}
	myInd := len(myList)
	myResult := 0

	if len(myList)%2 == 0 {
		myResult = (myList[myInd/2-1]+myList[myInd/2])/2
	} else {
		myResult = myList[myInd/2]
	}
	//fmt.Println("Median: ",myResult)
	return myResult
}