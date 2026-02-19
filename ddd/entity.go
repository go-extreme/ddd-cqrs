package ddd

// Entity represents a domain object with a unique identity.
// All domain entities must implement this interface.
type Entity interface {
	ID() string
}

// BaseEntity provides a default implementation for Entity.
// Embed this in your domain entities to handle ID management.
type BaseEntity struct {
	id string
}

// NewBaseEntity creates a new entity with auto-generated ID based on config.
// Uses default config if not provided.
func NewBaseEntity(config ...AggregateConfig) BaseEntity {
	var id string
	cfg := defaultConfig
	if len(config) > 0 {
		cfg = config[0]
	}

	switch cfg.IDGenerator {
	case IDGeneratorSnowflake:
		id = generateSnowflakeID()
	default:
		id = generateUUIDv7()
	}

	return BaseEntity{id: id}
}

// NewBaseEntityWithID creates a new entity with a custom ID.
// If id is empty, generates ID using configured generator (default: UUIDv7).
func NewBaseEntityWithID(id string, config ...AggregateConfig) BaseEntity {
	if id == "" {
		return NewBaseEntity(config...)
	}

	return BaseEntity{id: id}
}

// ID returns the unique identifier of the entity.
func (e *BaseEntity) ID() string {
	return e.id
}
