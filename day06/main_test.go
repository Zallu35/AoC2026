package main

import (
	"slices"
	"testing"

	"github.com/Zallu35/AoC2026/utils"
)

func TestParseInputData(t *testing.T) {
	data, err := utils.GetInputDataAsStrings("../inputs/day06/exampleData01")
	if err != nil {
		t.Fatalf("Unexpected error reading file: %v", err)
	}
	parsedData := parseInputData(data)
	expectedMap := map[string][]string{
		"1": {"4", "6", "3"},
		"2": {"9", "5"},
		"3": {"1", "8"},
		"4": {"1", "9"},
		"5": {"7", "6", "2"},
		"6": {"1", "9", "5", "8"},
		"7": {"8", "5"},
		"8": {"7", "3", "6"},
		"9": {"4", "2", "6"},
	}
	for key, value := range expectedMap {
		outputCheck, ok := parsedData[key]
		if !ok {
			t.Errorf("Missing an expected key in parsed input data! Missing key: %v", key)
		}
		if len(outputCheck) != len(value) {
			t.Errorf("Mismatch of expceted and parsed value lengths! Key: %v. Expected len: %v. Actual len: %v.", key, len(value), len(outputCheck))
		}
		for _, item := range value {
			if !slices.Contains(outputCheck, item) {
				t.Errorf("Expected value entry missing from parsed input data! Missing entry: %v", item)
			}
		}
	}
}

func TestStepOne(t *testing.T) {
	data, err := utils.GetInputDataAsStrings("../inputs/day06/exampleData01")
	if err != nil {
		t.Fatalf("Unexpected error reading file: %v", err)
	}
	testOutput := stepOne(data)
	if testOutput != "6" {
		t.Errorf("Incorrect center point! Got: %v. Expected: 6.", testOutput)
	}

}
