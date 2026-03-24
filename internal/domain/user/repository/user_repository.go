package repository

import (
	"context"

	"go-template/internal/domain/user/entity"
)

type UserRepository interface {
	Save(ctx context.Context, user *entity.User) (*entity.User, error)
}
