package main

import "testing"

func TestMultiple(t *testing.T) {
	result := Multiply(2.5, 7.5)
	var expected float32 = 18.7500002
	if result != expected {
		t.Errorf("Multiply(2.5, 7.5)=%v, Expected=%v", result, expected)
	}
}
