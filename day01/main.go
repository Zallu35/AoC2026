package main

import (
	"fmt"
	"strconv"

	"github.com/Zallu35/AoC2026/utils"
)

func main() {
	solutionOne, err := partOne("./inputs/day01")
	if err != nil {
		fmt.Printf("Error with step one: %v", err)
		return
	}
	fmt.Println(solutionOne)
	solutionTwo, err := partTwo("./inputs/day01")
	if err != nil {
		fmt.Printf("Error with step two: %v", err)
		return
	}
	fmt.Println(solutionTwo)
}

func partOne(filepath string) (int, error) {
	data, err := utils.GetInputDataAsStrings(filepath)
	if err != nil {
		return 0, fmt.Errorf("GetInputDataAsStrings error: %v", err)
	}
	counts := make(map[string]int)
	for _, item := range data {
		counts[item]++
	}
	f, s, t := 2, 1, 0
	numF, numS, numT := "", "", ""
	for num, count := range counts {
		if count > t {
			if count > s {
				if count > f {
					numT = numS
					numS = numF
					numF = num
					t = s
					s = f
					f = count
					continue
				}
				numT = numS
				numS = num
				t = s
				s = count
				continue
			}
			numT = num
			t = count
			continue
		}
	}
	intF, err := strconv.Atoi(numF)
	if err != nil {
		return 0, fmt.Errorf("Error converting first num: %v", err)
	}
	intS, err := strconv.Atoi(numS)
	if err != nil {
		return 0, fmt.Errorf("Error converting second num: %v", err)
	}
	intT, err := strconv.Atoi(numT)
	if err != nil {
		return 0, fmt.Errorf("Error converting third num: %v", err)
	}
	return intF * intS * intT, nil
}

func partTwo(filepath string) (int, error) {
	data, err := utils.GetInputDataAsStrings(filepath)
	if err != nil {
		return 0, fmt.Errorf("GetInputDataAsStrings error: %v", err)
	}
	counts := make(map[string]int)
	for _, item := range data {
		counts[item]++
	}
	f, s, t := 30000, 20000, 10000
	numF, numS, numT := "", "", ""
	for num, count := range counts {
		if count < f {
			if count < s {
				if count < t {
					numF = numS
					numS = numF
					numT = num
					f = s
					s = f
					t = count
					continue
				}
				numF = numS
				numS = num
				f = s
				s = count
				continue
			}
			numF = num
			f = count
			continue
		}
	}
	intF, err := strconv.Atoi(numF)
	if err != nil {
		return 0, fmt.Errorf("Error converting first num: %v", err)
	}
	intS, err := strconv.Atoi(numS)
	if err != nil {
		return 0, fmt.Errorf("Error converting second num: %v", err)
	}
	intT, err := strconv.Atoi(numT)
	if err != nil {
		return 0, fmt.Errorf("Error converting third num: %v", err)
	}
	return intF * intS * intT, nil
}
