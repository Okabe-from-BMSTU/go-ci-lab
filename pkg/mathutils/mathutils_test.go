package mathutils

import "testing"

func TestAdd(t *testing.T) {
	if Add(2, 3) != 5 {
		t.Error("Add(2, 3) should be 5")
	}
	if Add(-1, 4) != 3 {
		t.Error("Add(-1, 4) should be 3")
	}
}

func TestSubtract(t *testing.T) {
	if Subtract(10, 3) != 7 {
		t.Error("Subtract(10, 3) should be 7")
	}
	if Subtract(3, 5) != -2 {
		t.Error("Subtract(3, 5) should be -2")
	}
}

func TestMultiply(t *testing.T) {
	if Multiply(4, 5) != 20 {
		t.Error("Multiply(4, 5) should be 20")
	}
	if Multiply(7, 0) != 0 {
		t.Error("Multiply(7, 0) should be 0")
	}
}

