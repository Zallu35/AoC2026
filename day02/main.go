package main

import (
	"fmt"

	"github.com/Zallu35/AoC2026/utils"
)

func main() {
	stepOneOutput, err := StepOne("./inputs/day02")
	if err != nil {
		fmt.Printf("Error with step one: %v\n", err)
		return
	}
	fmt.Println("Step one output:")
	for _, entry := range stepOneOutput {
		fmt.Println(entry)
	}
	stepTwoOutput, err := StepTwo("./inputs/day02")
	if err != nil {
		fmt.Printf("Error with step two: %v\n", err)
		return
	}
	fmt.Println("Step two output:")
	for _, entry := range stepTwoOutput {
		fmt.Println(entry)
	}
}

func StepOne(filepath string) ([]int, error) {
	inputData, err := utils.GetInputDataAsStrings(filepath)
	if err != nil {
		return []int{}, fmt.Errorf("GetInputDataAsStrings error: %v", err)
	}
	colorPositions := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	outList := []int{}
	for _, instructionSet := range inputData {
		dist := utils.DayTwoCalculateTotalDistance(instructionSet, colorPositions)
		outList = append(outList, dist)
	}
	return outList, nil
}

func StepTwo(filepath string) ([]int, error) {
	inputData, err := utils.GetInputDataAsStrings(filepath)
	if err != nil {
		return []int{}, fmt.Errorf("GetInputAsStrings error %v", err)
	}
	colorPositions := map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
	outList := []int{}
	for _, instructionSet := range inputData {
		startLoc := "r"
		counts := map[string]int{}
		newPath := ""
		potentials := []string{}
		for _, instruction := range instructionSet {
			counts[string(instruction)]++
		}
		for k, _ := range counts {
			potentials = append(potentials, k)
		}
		maxDistanceOrder := utils.DayTwoRecursiveFunction(colorPositions, startLoc, potentials, newPath)
		for _, loc := range maxDistanceOrder {
			for i := 0; i < counts[string(loc)]; i++ {
				newPath += string(loc)
			}
		}
		dist := utils.DayTwoCalculateTotalDistance(newPath, colorPositions)
		outList = append(outList, dist)
	}
	return outList, nil
}
