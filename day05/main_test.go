package main

import (
	"testing"

	"github.com/Zallu35/AoC2026/utils"
)

func TestStepOne(t *testing.T) {
	exampleData, err := utils.GetInputDataAsStrings("../inputs/day05/exampleData01")
	if err != nil {
		t.Fatalf("Error reading file: %v", err)
	}
	outVal, err := stepOne(exampleData)
	if err != nil {
		t.Fatalf("Error with stepOne: %v", err)
	}
	if outVal != 4268 {
		t.Errorf("Incorrect output! Expected: 4268. Got: %v", outVal)
	}
}
