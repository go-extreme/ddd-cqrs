package app

import (
	"context"

	"github.com/go-extreme/ddd-cqrs/errs"
	"github.com/go-extreme/ddd-cqrs/utils"
)

type Command[Payload any] interface {
	Execute(ctx context.Context, payload Payload) (*utils.UniqueEntityID, *errs.Error)
}

type Query[Payload any, Response any] interface {
	Ask(ctx context.Context, payload Payload) (Response, *errs.Error)
}
