package main

import (
	"fmt"
	"slices"

	"github.com/Zallu35/AoC2026/utils"
)

func main() {
	treeSquares, err := StepOne("./inputs/day03/day03")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("StepOne squares: %v\n", treeSquares)
	rotatedSquares, err := StepTwo("./inputs/day03/day03")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	fmt.Printf("StepTwo squares: %v\nTotal squares: %v\n", rotatedSquares, treeSquares+rotatedSquares)
}

func StepOne(filepath string) (int, error) {
	input, err := utils.GetInputDataAsStrings(filepath)
	if err != nil {
		return 0, fmt.Errorf("GetInputDataAsStrings error: %v", err)
	}
	numSquares := 0
	coordMap := map[int][]int{} //this map and the loop that follows create coordinate points for every tree
	for index, line := range input {
		for j, char := range line {
			if string(char) == "#" {
				coordMap[index] = append(coordMap[index], j)
			}
		}
	}
	for k, v := range coordMap { //coordinates look like (k,v[index])
		trees := len(v)
		if trees <= 1 { //if there aren't two trees in a row there can't be a square made from them
			continue
		}
		for i, topLeft := range v { // logic is based off the top left corner of the square
			if i == trees-1 { //if this is the last tree in the row we can't make a square. This also prevents invalid indexing
				continue
			}
			for _, topRight := range v[i+1:] { //now we iterate over the remaining trees in the row to find all squares with the same top left corner
				distance := topRight - topLeft
				botIndex := k + distance
				botRow, ok := coordMap[botIndex]
				if !ok {
					continue
				}
				botLeftExists := slices.Contains(botRow, topLeft)
				botRightExists := slices.Contains(botRow, topRight)
				if !botLeftExists || !botRightExists {
					continue
				}
				numSquares++
			}
		}
	}
	return numSquares, nil
}

func StepTwo(filepath string) (int, error) {
	treeMap, err := utils.GetInputDataAsStrings(filepath)
	if err != nil {
		return 0, fmt.Errorf("GetInputDataAsStrings error: %v", err)
	}
	rotatedSquares := 0
	coordMap := map[int][]int{} //same coordinate map as step one
	for index, line := range treeMap {
		for j, char := range line {
			if string(char) == "#" {
				coordMap[index+1] = append(coordMap[index+1], j)
			}
		}
	}
	depth := len(treeMap)
	for k, v := range coordMap { //coordinates look like (k,v[index])
		if k > depth-2 { //a rotated square cannot exist if there are only 2 rows remaining
			continue
		}
		for _, topCorner := range v { // logic is based off the top corner of the square
			for j := k + 1; j <= depth-1; j++ { //iterating through every row below the current row to look for squares, except the last row because you need a minimum of 3 rows to make a rotated square
				treeNums, ok := coordMap[j]
				if !ok {
					continue
				}
				for _, treeNum := range treeNums {
					longSide := topCorner - treeNum //here's where the logic starts. We're defining a right triangle with the two tree coordinates and using those dimensions to check if there are trees that complete the square
					if longSide <= 0 {              //this prevents squares from being counted twice
						continue
					}
					shortSide := j - k
					rightCornerRow, rightOK := coordMap[k+longSide]
					bottomCornerRow, bottomOK := coordMap[j+longSide]
					if !rightOK || !bottomOK {
						continue
					}
					rightCornerExists := slices.Contains(rightCornerRow, topCorner+shortSide)
					bottomCornerExists := slices.Contains(bottomCornerRow, treeNum+shortSide)
					if !rightCornerExists || !bottomCornerExists {
						continue
					}
					rotatedSquares++
				}
			}
		}
	}
	return rotatedSquares, nil
}
