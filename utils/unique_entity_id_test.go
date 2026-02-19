package utils

import (
	"testing"
)

func TestNewUniqueID(t *testing.T) {
	id := NewUniqueID()
	if id == nil {
		t.Fatal("Expected non-nil ID")
	}
	if id.Value() == "" {
		t.Error("Expected non-empty ID value")
	}
}

func TestNewUniqueIDWithValue(t *testing.T) {
	customID := "test-id-123"
	id := NewUniqueID(customID)
	if id.Value() != customID {
		t.Errorf("Expected %s, got %s", customID, id.Value())
	}
}

func TestUniqueIDEquals(t *testing.T) {
	id1 := NewUniqueID("same-id")
	id2 := NewUniqueID("same-id")
	id3 := NewUniqueID("different-id")

	if !id1.Equals(id2) {
		t.Error("Expected IDs to be equal")
	}
	if id1.Equals(id3) {
		t.Error("Expected IDs to be different")
	}
	if id1.Equals(nil) {
		t.Error("Expected false when comparing with nil")
	}
}

func TestUniqueIDString(t *testing.T) {
	id := NewUniqueID("test-123")
	if id.String() != "test-123" {
		t.Errorf("Expected test-123, got %s", id.String())
	}
}
