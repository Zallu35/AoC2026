package utils

import (
	"testing"
)

var DayTwoPosIDs = map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}

func TestGetInputDataAsStrings(t *testing.T) {
	data, err := GetInputDataAsStrings("./test_input_file01")
	if err != nil {
		t.Fatalf("GetInputDataAsStrings internal error: %v", err)
	}
	if data[0] != "42" || data[1] != "77" || data[2] != "101" || data[3] != "18" || data[4] != "212" || data[5] != "61" {
		t.Errorf("Input data read invalid, Got: %v, %v, %v, %v, %v, %v. Expected: 42, 77, 101, 18, 212, 61", data[0], data[1], data[2], data[3], data[4], data[5])
	}
}

// make tests for the day two utils before pushing to git
func TestDayTwoFindDistance(t *testing.T) {
	testGreaterThanLogic := DayTwoFindDistance(DayTwoPosIDs, "r", "g")
	testLessThanLogic := DayTwoFindDistance(DayTwoPosIDs, "o", "r")
	testSamePos := DayTwoFindDistance(DayTwoPosIDs, "r", "r")
	if testGreaterThanLogic != 3 || testLessThanLogic != 5 || testSamePos != 6 {
		t.Errorf("Logic for calculation is incorrect, GreaterThan: %v, LessThan: %v, SamePos: %v. Expected 4, 5, 6", testGreaterThanLogic, testLessThanLogic, testSamePos)
	}
}

func TestDayTwoCalculateTotalDistance(t *testing.T) {
	basicTest := DayTwoCalculateTotalDistance("ogv", DayTwoPosIDs)
	wrapTest := DayTwoCalculateTotalDistance("grg", DayTwoPosIDs)
	if basicTest != 5 {
		t.Errorf("Basic calculation error: expected 5, got %v", basicTest)
	}
	if wrapTest != 9 {
		t.Errorf("Error calculating wrap: expected 9, got %v", wrapTest)
	}
}

func TestDayTwoRecursiveFunction(t *testing.T) {
	simple := DayTwoRecursiveFunction(DayTwoPosIDs, "r", []string{"o", "g"}, "")
	lessSimple := DayTwoRecursiveFunction(DayTwoPosIDs, "y", []string{"y", "r", "v"}, "")
	fullList := DayTwoRecursiveFunction(DayTwoPosIDs, "r", []string{"r", "o", "y", "g", "b", "v"}, "")
	if simple != "go" {
		t.Errorf("Recursion logic error, expected: go, got %v", simple)
	}
	if lessSimple != "yrv" {
		t.Errorf("Error with same pos distance calculation, expected yrvg, got %v", lessSimple)
	}
	if fullList != "rvbgyo" {
		t.Errorf("Max distance order with all characters should be rvbgyo, got %v", fullList)
	}
}
