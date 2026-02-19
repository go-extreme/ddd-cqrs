package utils

import "fmt"

type Validator interface {
	Validate(value interface{}) error
}

type ValidationRule func(value interface{}) error

type Guard struct {
	rules []ValidationRule
}

func NewGuard() *Guard {
	return &Guard{rules: make([]ValidationRule, 0)}
}

func (g *Guard) AddRule(rule ValidationRule) *Guard {
	g.rules = append(g.rules, rule)
	return g
}

func (g *Guard) Validate(value interface{}) error {
	for _, rule := range g.rules {
		if err := rule(value); err != nil {
			return err
		}
	}
	return nil
}

func Required(fieldName string) ValidationRule {
	return func(value interface{}) error {
		if value == nil {
			return fmt.Errorf("%s is required", fieldName)
		}
		if str, ok := value.(string); ok && str == "" {
			return fmt.Errorf("%s is required", fieldName)
		}
		return nil
	}
}

func MinLength(fieldName string, min int) ValidationRule {
	return func(value interface{}) error {
		if str, ok := value.(string); ok {
			if len(str) < min {
				return fmt.Errorf("%s must be at least %d characters", fieldName, min)
			}
		}
		return nil
	}
}

func MaxLength(fieldName string, max int) ValidationRule {
	return func(value interface{}) error {
		if str, ok := value.(string); ok {
			if len(str) > max {
				return fmt.Errorf("%s must be at most %d characters", fieldName, max)
			}
		}
		return nil
	}
}
