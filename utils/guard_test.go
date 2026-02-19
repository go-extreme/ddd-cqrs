package utils

import (
	"testing"
)

func TestRequired(t *testing.T) {
	rule := Required("field")
	if err := rule(""); err == nil {
		t.Error("Expected error for empty string")
	}
	if err := rule("value"); err != nil {
		t.Error("Expected no error for non-empty string")
	}
	if err := rule(nil); err == nil {
		t.Error("Expected error for nil")
	}
}

func TestMinLength(t *testing.T) {
	rule := MinLength("field", 5)
	if err := rule("abc"); err == nil {
		t.Error("Expected error for short string")
	}
	if err := rule("abcdef"); err != nil {
		t.Error("Expected no error for long enough string")
	}
}

func TestMaxLength(t *testing.T) {
	rule := MaxLength("field", 5)
	if err := rule("abcdef"); err == nil {
		t.Error("Expected error for long string")
	}
	if err := rule("abc"); err != nil {
		t.Error("Expected no error for short string")
	}
}

func TestGuardValidate(t *testing.T) {
	guard := NewGuard()
	guard.AddRule(Required("field")).AddRule(MinLength("field", 3))
	
	if err := guard.Validate(""); err == nil {
		t.Error("Expected error for empty string")
	}
	if err := guard.Validate("ab"); err == nil {
		t.Error("Expected error for short string")
	}
	if err := guard.Validate("abc"); err != nil {
		t.Error("Expected no error for valid string")
	}
}
