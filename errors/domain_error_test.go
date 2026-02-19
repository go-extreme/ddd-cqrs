package errors

import (
	"testing"
)

func TestNewBadRequest(t *testing.T) {
	err := NewBadRequest("invalid input")
	if err.Type != BadRequest {
		t.Errorf("Expected BadRequest, got %s", err.Type)
	}
	if err.Message != "invalid input" {
		t.Error("Expected message to match")
	}
}

func TestNewNotFound(t *testing.T) {
	err := NewNotFound("resource not found")
	if err.Type != NotFound {
		t.Errorf("Expected NotFound, got %s", err.Type)
	}
}

func TestNewConflict(t *testing.T) {
	err := NewConflict("conflict")
	if err.Type != Conflict {
		t.Errorf("Expected Conflict, got %s", err.Type)
	}
}

func TestNewUnexpected(t *testing.T) {
	err := NewUnexpected("unexpected error")
	if err.Type != Unexpected {
		t.Errorf("Expected Unexpected, got %s", err.Type)
	}
}

func TestDomainErrorError(t *testing.T) {
	err := NewBadRequest("test")
	if err.Error() != "test" {
		t.Errorf("Expected 'test', got %s", err.Error())
	}
}
