package infrastructure

import (
	"context"
	"time"

	"gorm.io/gorm"

	"go-template/internal/domain/user/entity"
	"go-template/internal/domain/user/repository"
	"go-template/internal/model"
)

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repository.UserRepository {
	return &userRepo{db: db}
}

func toUserModel(e *entity.User) *model.User {
	return &model.User{
		ID:        e.ID,
		Username:  e.Username,
		Nickname:  e.Nickname,
		Email:     string(e.Email),
		Phone:     string(e.Phone),
		Avatar:    e.Avatar,
		Status:    e.Status,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func toUserEntity(m *model.User) *entity.User {
	return &entity.User{
		ID:        m.ID,
		Username:  m.Username,
		Nickname:  m.Nickname,
		Email:     entity.Email(m.Email),
		Phone:     entity.Phone(m.Phone),
		Avatar:    m.Avatar,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func (r *userRepo) Save(ctx context.Context, user *entity.User) (*entity.User, error) {
	now := time.Now().Unix()
	userModel := toUserModel(user)
	userModel.CreatedAt = now
	userModel.UpdatedAt = now

	if err := r.db.WithContext(ctx).Create(userModel).Error; err != nil {
		return nil, err
	}

	user.ID = userModel.ID
	user.CreatedAt = now
	user.UpdatedAt = now
	return user, nil
}
