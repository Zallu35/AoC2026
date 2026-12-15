package main

import (
	"fmt"
	"strings"

	"github.com/Zallu35/AoC2026/utils"
)

func main() {
	inputData, err := utils.GetInputDataAsStrings("./inputs/day04/inputData")
	if err != nil {
		fmt.Printf("Error reading input file: %v\n", err)
		return
	}
	instCount := stepOne(inputData)
	fmt.Printf("Sum of shortest instructions: %v\n", instCount)

	var longBarcode strings.Builder //step two needs all our input data to be merged into one long barcode. strings.Builder is the more efficient way to accomplish this.
	for _, barcode := range inputData {
		longBarcode.WriteString(barcode)
	}
	stepTwoCount := stepOne([]string{longBarcode.String()})
	fmt.Printf("LongBarcode shortest length: %v\n", stepTwoCount)
}

func stepOne(inputData []string) int {
	totalInstructions := 0
	for _, barcode := range inputData { //each index in the input data slice is a different barcode
		for l := 1; l <= len(barcode); l++ { //this will loop through all possible lengths of the shortest input pattern
			pattern := make([]rune, l)       //this will be used to build the pattern from the given barcode
			ok := true                       //boolean used to identify when to add a length to the total instruction count
			for i, letter := range barcode { //looping through each letter in the barcode
				if letter == '?' { //value of '?' can be anything so we skip them. This can be removed if it becomes necessary to know positions of '?' later
					continue
				}
				pos := i % l           //the remainder of i/l is the index of the position the letter would have to be in for a pattern of length l
				if pattern[pos] == 0 { //0 means there's no letter in that index of the pattern yet so we put it there
					pattern[pos] = letter
				} else if pattern[pos] != letter { //if there is a letter there and it doesn't match our current letter our pattern is ruined and we need to move on to the next length
					ok = false
					break
				}
			}
			if ok { //if we make it through all the letters in the barcode and ok is still true we've found our shortest pattern, add the length and move to the next barcode
				totalInstructions += l
				break
			}
		}
	}
	return totalInstructions
}
