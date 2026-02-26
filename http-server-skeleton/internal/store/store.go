package store

import (
	"context"
	"errors"

	"http-server-skeleton/internal/model"
)

var (
	ErrDuplicateEmail = errors.New("duplicate email")
)

type UserStore interface {
	Create(ctx context.Context, u model.User) (model.User, error)
}
