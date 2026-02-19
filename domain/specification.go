package domain

import (
	"errors"
	"github.com/go-extreme/ddd-cqrs/utils"
)

type Specification[T any] interface {
	IsSatisfiedBy(candidate T) bool
	And(other Specification[T]) Specification[T]
	Or(other Specification[T]) Specification[T]
	Not() Specification[T]
	Validate(candidate T) utils.Result[T]
}

type BaseSpecification[T any] struct {
	predicate    func(T) bool
	errorMessage string
}

func NewSpecification[T any](predicate func(T) bool) Specification[T] {
	return &BaseSpecification[T]{predicate: predicate, errorMessage: "specification not satisfied"}
}

func NewSpecificationWithError[T any](predicate func(T) bool, errorMessage string) Specification[T] {
	return &BaseSpecification[T]{predicate: predicate, errorMessage: errorMessage}
}

func (s *BaseSpecification[T]) IsSatisfiedBy(candidate T) bool {
	return s.predicate(candidate)
}

func (s *BaseSpecification[T]) Validate(candidate T) utils.Result[T] {
	if s.IsSatisfiedBy(candidate) {
		return utils.Ok(candidate)
	}
	return utils.Err[T](errors.New(s.errorMessage))
}

func (s *BaseSpecification[T]) And(other Specification[T]) Specification[T] {
	return &andSpecification[T]{left: s, right: other}
}

func (s *BaseSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &orSpecification[T]{left: s, right: other}
}

func (s *BaseSpecification[T]) Not() Specification[T] {
	return &notSpecification[T]{spec: s}
}

type andSpecification[T any] struct {
	left  Specification[T]
	right Specification[T]
}

func (a *andSpecification[T]) IsSatisfiedBy(candidate T) bool {
	return a.left.IsSatisfiedBy(candidate) && a.right.IsSatisfiedBy(candidate)
}

func (a *andSpecification[T]) And(other Specification[T]) Specification[T] {
	return &andSpecification[T]{left: a, right: other}
}

func (a *andSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &orSpecification[T]{left: a, right: other}
}

func (a *andSpecification[T]) Not() Specification[T] {
	return &notSpecification[T]{spec: a}
}

func (a *andSpecification[T]) Validate(candidate T) utils.Result[T] {
	if a.IsSatisfiedBy(candidate) {
		return utils.Ok(candidate)
	}
	return utils.Err[T](errors.New("and specification not satisfied"))
}

type orSpecification[T any] struct {
	left  Specification[T]
	right Specification[T]
}

func (o *orSpecification[T]) IsSatisfiedBy(candidate T) bool {
	return o.left.IsSatisfiedBy(candidate) || o.right.IsSatisfiedBy(candidate)
}

func (o *orSpecification[T]) And(other Specification[T]) Specification[T] {
	return &andSpecification[T]{left: o, right: other}
}

func (o *orSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &orSpecification[T]{left: o, right: other}
}

func (o *orSpecification[T]) Not() Specification[T] {
	return &notSpecification[T]{spec: o}
}

func (o *orSpecification[T]) Validate(candidate T) utils.Result[T] {
	if o.IsSatisfiedBy(candidate) {
		return utils.Ok(candidate)
	}
	return utils.Err[T](errors.New("or specification not satisfied"))
}

type notSpecification[T any] struct {
	spec Specification[T]
}

func (n *notSpecification[T]) IsSatisfiedBy(candidate T) bool {
	return !n.spec.IsSatisfiedBy(candidate)
}

func (n *notSpecification[T]) And(other Specification[T]) Specification[T] {
	return &andSpecification[T]{left: n, right: other}
}

func (n *notSpecification[T]) Or(other Specification[T]) Specification[T] {
	return &orSpecification[T]{left: n, right: other}
}

func (n *notSpecification[T]) Not() Specification[T] {
	return n.spec
}

func (n *notSpecification[T]) Validate(candidate T) utils.Result[T] {
	if n.IsSatisfiedBy(candidate) {
		return utils.Ok(candidate)
	}
	return utils.Err[T](errors.New("not specification not satisfied"))
}
