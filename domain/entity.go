package domain

import "github.com/go-extreme/ddd-cqrs/utils"

type IEntity interface {
	ID() *utils.UniqueEntityID
	Props() interface{}
	Equals(*Entity) bool
}

type Entity struct {
	id    *utils.UniqueEntityID
	props interface{}
}

func NewEntity(props interface{}, id ...*utils.UniqueEntityID) *Entity {
	var entityID *utils.UniqueEntityID
	if len(id) > 0 && id[0] != nil {
		entityID = id[0]
	} else {
		entityID = utils.NewUniqueID()
	}
	return &Entity{id: entityID, props: props}
}

func (e *Entity) ID() *utils.UniqueEntityID {
	return e.id
}

func (e *Entity) Props() interface{} {
	return e.props
}

func (e *Entity) Equals(other *Entity) bool {
	if other == nil {
		return false
	}
	return e.id.Equals(other.id)
}
