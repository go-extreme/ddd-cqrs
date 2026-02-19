package domain

import (
	"testing"
)

func TestValueObjectEquals(t *testing.T) {
	vo1 := NewBaseValueObject("test")
	vo2 := NewBaseValueObject("test")
	vo3 := NewBaseValueObject("different")

	if !vo1.Equals(vo2) {
		t.Error("Expected value objects with same props to be equal")
	}
	if vo1.Equals(vo3) {
		t.Error("Expected value objects with different props to be unequal")
	}
	if vo1.Equals(nil) {
		t.Error("Expected false when comparing with nil")
	}
}
