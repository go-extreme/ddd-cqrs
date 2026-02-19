package app

import (
	"context"

	"github.com/go-extreme/ddd-cqrs/errors"
	"github.com/go-extreme/ddd-cqrs/utils"
)

type Command[Payload any] interface {
	Execute(ctx context.Context, payload Payload) (*utils.UniqueEntityID, *errors.DomainError)
}

type Query[Payload any, Response any] interface {
	Ask(ctx context.Context, payload Payload) (Response, *errors.DomainError)
}
