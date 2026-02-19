package domain

import (
	"testing"
	"github.com/go-extreme/ddd-cqrs/utils"
)

func TestEntityEquals(t *testing.T) {
	id1 := utils.NewUniqueID("id-1")
	id2 := utils.NewUniqueID("id-2")

	e1 := NewEntity("props", id1)
	e2 := NewEntity("props", id1)
	e3 := NewEntity("props", id2)

	if !e1.Equals(e2) {
		t.Error("Expected entities with same ID to be equal")
	}
	if e1.Equals(e3) {
		t.Error("Expected entities with different IDs to be unequal")
	}
	if e1.Equals(nil) {
		t.Error("Expected false when comparing with nil")
	}
}

func TestEntityID(t *testing.T) {
	id := utils.NewUniqueID("test-id")
	e := NewEntity("props", id)
	if !e.ID().Equals(id) {
		t.Error("Expected entity ID to match")
	}
}
