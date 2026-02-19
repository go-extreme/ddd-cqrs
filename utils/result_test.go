package utils

import (
	"errors"
	"testing"
)

func TestOk(t *testing.T) {
	r := Ok(42)
	if !r.IsOk() {
		t.Error("Expected Ok result")
	}
	if r.Unwrap() != 42 {
		t.Errorf("Expected 42, got %d", r.Unwrap())
	}
}

func TestErr(t *testing.T) {
	err := errors.New("test error")
	r := Err[int](err)
	if !r.IsErr() {
		t.Error("Expected Err result")
	}
	if r.Error() != err {
		t.Error("Expected error to match")
	}
}

func TestUnwrapOr(t *testing.T) {
	r := Err[int](errors.New("error"))
	if r.UnwrapOr(10) != 10 {
		t.Error("Expected default value")
	}
}

func TestMap(t *testing.T) {
	r := Ok(5)
	mapped := Map(r, func(v int) int { return v * 2 })
	if mapped.Unwrap() != 10 {
		t.Errorf("Expected 10, got %d", mapped.Unwrap())
	}
}

func TestFlatMap(t *testing.T) {
	r := Ok(5)
	result := FlatMap(r, func(v int) Result[int] {
		if v > 0 {
			return Ok(v * 2)
		}
		return Err[int](errors.New("negative"))
	})
	if result.Unwrap() != 10 {
		t.Errorf("Expected 10, got %d", result.Unwrap())
	}
}
