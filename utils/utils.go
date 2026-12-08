package utils

import (
	"bufio"
	"fmt"
	"os"
)

func GetInputDataAsStrings(path string) ([]string, error) { //created helper function in anticipation of reuse for future day's input. Not optimal for every input as I learned later
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("GetInputDataAsStrings file open error: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var output []string
	for scanner.Scan() {
		line := scanner.Text()
		output = append(output, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("GetInputDataAsStrings scanner error: %v", err)
	}
	return output, nil
}

func DayTwoCalculateTotalDistance(instructionSet string, colorPositions map[string]int) int { //turned code into helper function for reuse in part two
	totalDistance := 0
	currentLoc := "r"
	for _, instruction := range instructionSet {
		nextLoc := string(instruction)
		moveDistance := DayTwoFindDistance(colorPositions, currentLoc, nextLoc)
		currentLoc = nextLoc
		totalDistance += moveDistance
	}
	return totalDistance
}

func DayTwoFindDistance(colorPosition map[string]int, currentLoc, nextLoc string) int { //turned code into helper function for reuse in part two
	currentID := colorPosition[currentLoc]
	nextID := colorPosition[nextLoc]
	moveDistance := 0
	if nextID <= currentID {
		moveDistance = 6 - currentID + nextID
	} else {
		moveDistance = nextID - currentID
	}
	return moveDistance
}

func DayTwoRecursiveFunction(colorPos map[string]int, loc string, potentialsList []string, currentOrder string) string {
	if len(potentialsList) <= 1 {
		currentOrder += potentialsList[0]
		return currentOrder
	}
	maxDistancePosition := ""
	maxDistance := 0
	nextPotentials := []string{}
	for _, option := range potentialsList {
		distance := DayTwoFindDistance(colorPos, loc, option)
		if distance > maxDistance {
			if maxDistancePosition != "" {
				nextPotentials = append(nextPotentials, maxDistancePosition)
			}
			maxDistancePosition = option
			maxDistance = distance
		} else {
			nextPotentials = append(nextPotentials, option)
		}
	}
	currentOrder += maxDistancePosition
	return DayTwoRecursiveFunction(colorPos, maxDistancePosition, nextPotentials, currentOrder)
}
