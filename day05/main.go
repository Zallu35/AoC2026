package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Zallu35/AoC2026/utils"
)

func main() {
	inputData, err := utils.GetInputDataAsStrings("./inputs/day05/inputData")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	sumOfButtonPresses, err := stepOne(inputData)
	if err != nil {
		fmt.Printf("Error with step one: %v\n", err)
		return
	}
	fmt.Printf("Step One output: %v\n", sumOfButtonPresses)

	sumOfFourDigitOutputs, err := stepTwo(inputData)
	if err != nil {
		fmt.Printf("Error with step two: %v\n", err)
		return
	}
	fmt.Printf("Step Two output: %v\n", sumOfFourDigitOutputs)
}

func stepOne(inputData []string) (int, error) {
	buttons := strings.Split(inputData[0], " ") //splitting the input into separate strings for later logic
	for i, button := range buttons {            //removing the leading and trailing brackets on each command to make later logic simpler
		buttons[i] = button[1 : len(button)-1]
	}
	numList, err := findAllNums(buttons) //this function gives me a list of every possible value when doing 3 iterations of every button command
	if err != nil {
		return 0, fmt.Errorf("findAllNums error: %v", err)
	}
	slices.Sort(numList)              //the order of the output doesn't matter for adding later, and this allows me to use slices.Compact to remove duplicates
	numList = slices.Compact(numList) //removing duplicates as the direction asks for the sum of unique numbers not all numbers
	total := 0
	for _, num := range numList {
		total += num
	}
	return total, nil
}

func stepTwo(inputData []string) (int, error) {
	buttons := strings.Split(inputData[0], " ") //splitting the input into separate strings for later logic
	for i, button := range buttons {            //removing the leading and trailing brackets on each command to make later logic simpler
		buttons[i] = button[1 : len(button)-1]
	}
	numList := []string{"0"}            //all paths start with 0
	for i := 0; i < len(numList); i++ { //looping this way instead of using range allows adding to the slice within the loop
		for _, command := range buttons { //apply each command to every value we've found
			output, err := applyCommand(command, numList[i])
			if err != nil {
				return 0, fmt.Errorf("Error applying command: %v", err)
			}
			intOut, err := strconv.Atoi(output)
			if err != nil {
				return 0, fmt.Errorf("Error converting command output to int: %v", err)
			}
			if intOut > 9999 { //anything with more than 4 digits gets ignored
				continue
			}
			if !slices.Contains(numList, output) { //if the value isn't already in our slice we add it to the slice
				numList = append(numList, output)
			}
		}
	}
	total := 0
	for _, num := range numList { //the list now has every number possible to obtain with the given instructions that has 4 or fewer digits so we sum them
		intNum, err := strconv.Atoi(num)
		if err != nil {
			return 0, fmt.Errorf("Error converting to int: %v", err)
		}
		total += intNum
	}
	return total, nil
}

func findAllNums(commands []string) ([]int, error) {
	numList := []int{}
	for _, command1 := range commands { //I loop through each command and set my display (variable "value") to 0
		value := "0"
		value2, err := applyCommand(command1, value) //apply the command I'm on and loop again
		if err != nil {
			return []int{}, fmt.Errorf("Error finding all nums: %v", err)
		}
		for _, command2 := range commands {
			value3, err := applyCommand(command2, value2) //apply each command to the output of my first command and loop again
			if err != nil {
				return []int{}, fmt.Errorf("Error finding all nums: %v", err)
			}
			for _, command3 := range commands {
				value4, err := applyCommand(command3, value3) //task is limited to 3 operations, hence 3 loops
				if err != nil {
					return []int{}, fmt.Errorf("Error finding all nums: %v", err)
				}
				intVal, err := strconv.Atoi(value4) //ultimately I do need do add all my outputs so I'm changing to ints here
				if err != nil {
					return []int{}, fmt.Errorf("Error finding all nums: %v", err)
				}
				numList = append(numList, intVal) //add the final value after each 3rd command to my output slice
			}
		}
	}
	return numList, nil
}

func applyCommand(command, value string) (string, error) {
	switch {
	case strings.Contains(command, "*"):
		intVal, err := strconv.Atoi(value) //convert our value to an int to do maths
		if err != nil {
			return value, fmt.Errorf("Error converting string: %v", err)
		}
		commandVal, err := strconv.Atoi(command[1:]) //convert our command number to an int for maths
		if err != nil {
			return value, fmt.Errorf("Error converting string: %v", err)
		}
		newVal := intVal * commandVal
		return strconv.Itoa(newVal), nil

	case strings.Contains(command, "/"):
		intVal, err := strconv.Atoi(value) //convert our value to an int to do maths
		if err != nil {
			return value, fmt.Errorf("Error converting string: %v", err)
		}
		commandVal, err := strconv.Atoi(command[1:]) //convert our command number to an int for maths
		if err != nil {
			return value, fmt.Errorf("Error converting string: %v", err)
		}
		newVal := intVal / commandVal //inputs should always be positive integers so go naturally floor divides for us
		return strconv.Itoa(newVal), nil

	case strings.Contains(command, "->"):
		startVal := string(command[0]) //the number being replaced
		endVal := string(command[3])   //the number doing the replacing
		outVal := ""
		for i, char := range value {
			if string(char) == startVal { //if we find the number being replaced
				outVal += endVal //we replace it
			} else {
				outVal += string(value[i]) //otherwise we keep the existing number
			}
		}
		return outVal, nil

	case strings.Contains(command, "oct"):
		intVal, err := strconv.Atoi(value) //I need the number to be an int rather than a string
		if err != nil {
			return value, fmt.Errorf("Error converting string: %v", err)
		}
		return fmt.Sprintf("%o", intVal), nil //%o formats my int to octal and returns it as a string

	case strings.Contains(command, "bksp"):
		if len(value) == 1 { //this covers both single digits needing to return to 0 and 0 itself
			return "0", nil
		}
		return value[:len(value)-1], nil //any other number gets the end digit cut off

	default:
		if value == "0" { //If the display shows 0 it needs to be replaced rather than added on to
			return command, nil
		}
		return value + command, nil
	}

}
