package main

import (
	"testing"

	"github.com/Zallu35/AoC2026/utils"
)

func TestStepOne(t *testing.T) {
	inputData, err := utils.GetInputDataAsStrings("../inputs/day04/exampleData01")
	if err != nil {
		t.Fatalf("Unexpected error reading input file: %v", err)
	}
	expectedVals := []int{3, 2, 5, 4, 1, 1, 16}
	for i, line := range inputData {
		patternLen := stepOne([]string{line})
		if patternLen != expectedVals[i] {
			t.Errorf("Incorrect output! Expected: %v. Got: %v", expectedVals[i], patternLen)
		}
	}
	finalVal := expectedVals[len(expectedVals)-1]
	total := stepOne(inputData)
	if total != finalVal {
		t.Errorf("Incorrect total! Expected: %v. Got: %v", finalVal, total)
	}
}
