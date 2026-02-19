package vo

// ValueObject represents an immutable domain object defined by its attributes.
// Value Objects have no identity and are compared by their values.
// All Value Objects must:
// - Be immutable (no setters)
// - Validate on creation
// - Implement value-based equality
type ValueObject interface {
	Equals(other ValueObject) bool
	IsValid() bool
}
