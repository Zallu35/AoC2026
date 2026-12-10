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
	for k, v := range coordMap { //coordinates look like (k,v)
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
