package main

import "testing"

func TestStepOne(t *testing.T) {
	out, err := StepOne("../inputs/day02/day02_example_data")
	if err != nil {
		t.Fatalf("Error in step one: %v", err)
	}
	if out[0] != 11 || out[1] != 30 || out[2] != 35 {
		t.Errorf("Error with step one logic. Expected: 11, 30, 35. Got: %v, %v, %v.", out[0], out[1], out[2])
	}
}

func TestStepTwo(t *testing.T) {
	out, err := StepTwo("../inputs/day02/day02_example_set_two")
	if err != nil {
		t.Fatalf("Error in step two: %v", err)
	}
	if out[0] != 32 || out[1] != 33 || out[2] != 55 || out[3] != 103 {
		t.Errorf("Error with step two logic. Expected: 32, 33, 55, 103. Got: %v, %v, %v, %v.", out[0], out[1], out[2], out[3])
	}
}
