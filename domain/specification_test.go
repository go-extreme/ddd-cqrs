package domain

import (
	"testing"
)

type User struct {
	Age    int
	Active bool
	Name   string
}

func TestSpecificationIsSatisfiedBy(t *testing.T) {
	isAdult := NewSpecification(func(u User) bool {
		return u.Age >= 18
	})

	user1 := User{Age: 20}
	user2 := User{Age: 15}

	if !isAdult.IsSatisfiedBy(user1) {
		t.Error("Expected user1 to satisfy adult spec")
	}
	if isAdult.IsSatisfiedBy(user2) {
		t.Error("Expected user2 to not satisfy adult spec")
	}
}

func TestSpecificationAnd(t *testing.T) {
	isAdult := NewSpecification(func(u User) bool {
		return u.Age >= 18
	})
	isActive := NewSpecification(func(u User) bool {
		return u.Active
	})

	adultAndActive := isAdult.And(isActive)

	user1 := User{Age: 20, Active: true}
	user2 := User{Age: 20, Active: false}
	user3 := User{Age: 15, Active: true}

	if !adultAndActive.IsSatisfiedBy(user1) {
		t.Error("Expected user1 to satisfy spec")
	}
	if adultAndActive.IsSatisfiedBy(user2) {
		t.Error("Expected user2 to not satisfy spec")
	}
	if adultAndActive.IsSatisfiedBy(user3) {
		t.Error("Expected user3 to not satisfy spec")
	}
}

func TestSpecificationOr(t *testing.T) {
	isAdult := NewSpecification(func(u User) bool {
		return u.Age >= 18
	})
	isActive := NewSpecification(func(u User) bool {
		return u.Active
	})

	adultOrActive := isAdult.Or(isActive)

	user1 := User{Age: 20, Active: false}
	user2 := User{Age: 15, Active: true}
	user3 := User{Age: 15, Active: false}

	if !adultOrActive.IsSatisfiedBy(user1) {
		t.Error("Expected user1 to satisfy spec")
	}
	if !adultOrActive.IsSatisfiedBy(user2) {
		t.Error("Expected user2 to satisfy spec")
	}
	if adultOrActive.IsSatisfiedBy(user3) {
		t.Error("Expected user3 to not satisfy spec")
	}
}

func TestSpecificationNot(t *testing.T) {
	isAdult := NewSpecification(func(u User) bool {
		return u.Age >= 18
	})

	isMinor := isAdult.Not()

	user1 := User{Age: 15}
	user2 := User{Age: 20}

	if !isMinor.IsSatisfiedBy(user1) {
		t.Error("Expected user1 to satisfy minor spec")
	}
	if isMinor.IsSatisfiedBy(user2) {
		t.Error("Expected user2 to not satisfy minor spec")
	}
}

func TestSpecificationComplex(t *testing.T) {
	isAdult := NewSpecification(func(u User) bool {
		return u.Age >= 18
	})
	isActive := NewSpecification(func(u User) bool {
		return u.Active
	})
	hasName := NewSpecification(func(u User) bool {
		return u.Name != ""
	})

	// (Adult AND Active) OR HasName
	spec := isAdult.And(isActive).Or(hasName)

	user1 := User{Age: 20, Active: true, Name: ""}
	user2 := User{Age: 15, Active: false, Name: "John"}
	user3 := User{Age: 15, Active: false, Name: ""}

	if !spec.IsSatisfiedBy(user1) {
		t.Error("Expected user1 to satisfy spec")
	}
	if !spec.IsSatisfiedBy(user2) {
		t.Error("Expected user2 to satisfy spec")
	}
	if spec.IsSatisfiedBy(user3) {
		t.Error("Expected user3 to not satisfy spec")
	}
}

func TestSpecificationValidate(t *testing.T) {
	isAdult := NewSpecificationWithError(func(u User) bool {
		return u.Age >= 18
	},
		"user must be 18 or older")

	user1 := User{Age: 20}
	user2 := User{Age: 15}

	result1 := isAdult.Validate(user1)
	if !result1.IsOk() {
		t.Error("Expected Ok result for adult user")
	}
	if result1.Unwrap().Age != 20 {
		t.Error("Expected to unwrap user")
	}

	result2 := isAdult.Validate(user2)
	if !result2.IsErr() {
		t.Error("Expected Err result for minor user")
	}
	if result2.Error().Error() != "user must be 18 or older" {
		t.Errorf("Expected custom error message, got %s", result2.Error().Error())
	}

	result2.Unwrap()
}

func TestSpecificationValidateWithChaining(t *testing.T) {
	isAdult := NewSpecificationWithError(func(u User) bool {
		return u.Age >= 18
	}, "must be adult")

	isActive := NewSpecificationWithError(func(u User) bool {
		return u.Active
	}, "must be active")

	spec := isAdult.And(isActive)

	user1 := User{Age: 20, Active: true}
	user2 := User{Age: 15, Active: true}

	result1 := spec.Validate(user1)
	if !result1.IsOk() {
		t.Error("Expected Ok result")
	}

	result2 := spec.Validate(user2)
	if !result2.IsErr() {
		t.Error("Expected Err result")
	}

	result2.Unwrap()
}

func TestSpecificationValidateWithUnwrapOr(t *testing.T) {
	isAdult := NewSpecification(func(u User) bool {
		return u.Age >= 18
	})

	user := User{Age: 15}
	defaultUser := User{Age: 18, Name: "Default"}

	result := isAdult.Validate(user)
	unwrapped := result.UnwrapOr(defaultUser)

	if unwrapped.Age != 18 {
		t.Error("Expected default user when validation fails")
	}
}
