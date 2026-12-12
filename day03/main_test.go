package main

import (
	"testing"
)

func TestStepOne(t *testing.T) {
	files := []string{"example01", "example02", "example03", "example04"}
	outputs := []int{}
	expected := []int{1, 2, 5, 30}
	for _, file := range files {
		numSquares, err := StepOne("../inputs/day03/day03_" + file)
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		outputs = append(outputs, numSquares)
	}
	for i, result := range outputs {
		if result != expected[i] {
			t.Errorf("Incorrect count! Expected: %v. Got %v.\n", expected[i], result)
		}
	}
}

func TestStepTwo(t *testing.T) {
	files := []string{"example05", "example06", "example07", "example08"}
	outputs := []int{}
	expected := []int{1, 6, 5, 196}
	for _, file := range files {
		orientedSquares, err := StepOne("../inputs/day03/day03_" + file)
		if err != nil {
			t.Fatalf("Unexpected error in step 1: %v", err)
		}
		rotatedSquares, err := StepTwo("../inputs/day03/day03_" + file)
		if err != nil {
			t.Fatalf("Unexpected error in step 2: %v", err)
		}
		outputs = append(outputs, orientedSquares+rotatedSquares)
	}
	for i, result := range outputs {
		if result != expected[i] {
			t.Errorf("Incorrect count! Expected: %v. Got %v\n", expected[i], result)
		}
	}
}
