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

func TestFindAllNums(t *testing.T) {
	inputList := []string{"1", "*4", "/2"}
	expectedOut := []int{111, 44, 5, 41, 16, 2, 1, 0, 0, 11, 4, 0, 1, 0, 0, 1, 0, 0, 11, 4, 0, 1, 0, 0, 1, 0, 0}
	numList, err := findAllNums(inputList)
	if err != nil {
		t.Fatalf("Error generating all nums: %v", err)
	}
	for i, num := range numList {
		if num != expectedOut[i] {
			t.Errorf("Incorrect Nums! Expected: %v. Got: %v.", expectedOut[i], num)
		}
	}
}

func TestApplyCommand(t *testing.T) {
	commandList := []string{"4", "*5", "/4", "2->8", "oct", "bksp"}
	inputs := []string{"4", "5", "16", "242", "44", "234"}
	expectedTransforms := []string{"44", "25", "4", "848", "54", "23"}
	expectedZeroTransforms := []string{"4", "0", "0", "0", "0", "0"}
	for i, command := range commandList {
		testOut, err := applyCommand(command, inputs[i])
		if err != nil {
			t.Fatalf("Unexpected Error: %v", err)
		}
		zeroOut, err := applyCommand(command, "0")
		if err != nil {
			t.Fatalf("Unexpected Error: %v", err)
		}
		if testOut != expectedTransforms[i] || zeroOut != expectedZeroTransforms[i] {
			t.Errorf("Incorrect output! Expected: %v. Got: %v. Zero Expected: %v. Zero Got: %v", expectedTransforms[i], testOut, expectedZeroTransforms[i], zeroOut)
		}
	}
}

func TestStepTwo(t *testing.T) {
	exampleData, err := utils.GetInputDataAsStrings("../inputs/day05/exampleData01")
	if err != nil {
		t.Fatalf("Error reading file: %v", err)
	}
	outVal, err := stepTwo(exampleData)
	if err != nil {
		t.Fatalf("Error with stepTwo: %v", err)
	}
	if outVal != 35332647 {
		t.Errorf("Incorrect step two output! Expected: 35332647. Got: %v", outVal)
	}
}
