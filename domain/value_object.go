package domain

import "reflect"

type ValueObject interface {
	Equals(other ValueObject) bool
}

type BaseValueObject struct {
	props interface{}
}

func NewBaseValueObject(props interface{}) *BaseValueObject {
	return &BaseValueObject{props: props}
}

func (v *BaseValueObject) Equals(other ValueObject) bool {
	if other == nil {
		return false
	}
	otherVO, ok := other.(*BaseValueObject)
	if !ok {
		return false
	}
	return reflect.DeepEqual(v.props, otherVO.props)
}

func (v *BaseValueObject) Props() interface{} {
	return v.props
}
