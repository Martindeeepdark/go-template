package service

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"go-template/internal/domain/user/entity"
	"go-template/internal/domain/user/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Create(ctx context.Context, user *entity.User, plainPassword string) (*entity.User, error) {
	if !user.Email.IsValid() {
		return nil, errors.New("invalid email")
	}
	if !user.Phone.IsValid() {
		return nil, errors.New("invalid phone")
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user.HashedPassword = string(hashed)

	return s.repo.Save(ctx, user)
}
