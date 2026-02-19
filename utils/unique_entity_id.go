package utils

import (
	"github.com/google/uuid"
)

type UniqueEntityID struct {
	value string
}

func NewUniqueID(id ...string) *UniqueEntityID {
	if len(id) > 0 && id[0] != "" {
		return &UniqueEntityID{value: id[0]}
	}
	uuidv7, _ := uuid.NewV7()
	return &UniqueEntityID{value: uuidv7.String()}
}

func (u *UniqueEntityID) Value() string {
	return u.value
}

func (u *UniqueEntityID) String() string {
	return u.value
}

func (u *UniqueEntityID) Equals(other *UniqueEntityID) bool {
	if other == nil {
		return false
	}
	return u.value == other.value
}
