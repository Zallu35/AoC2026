package utils

import "testing"

func TestGetInputDataAsStrings(t *testing.T) {
	data, err := GetInputDataAsStrings("./test_input_file01")
	if err != nil {
		t.Fatalf("GetInputDataAsStrings internal error: %v", err)
	}
	if data[0] != "42" || data[1] != "77" || data[2] != "101" || data[3] != "18" || data[4] != "212" || data[5] != "61" {
		t.Errorf("Input data read invalid, Got: %v, %v, %v, %v, %v, %v. Expected: 42, 77, 101, 18, 212, 61", data[0], data[1], data[2], data[3], data[4], data[5])
	}
}
