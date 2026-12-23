package infrastructure

import (
	"context"
	"sync"
	"time"

	"go-template/internal/domain/user/entity"
	"go-template/internal/domain/user/repository"
)

// The demo keeps no credentials and discards all users when the process exits.
type memoryUsers struct {
	mu    sync.Mutex
	users []entity.User
}

func NewMemoryUserRepository() repository.UserRepository { return &memoryUsers{} }

func (m *memoryUsers) Save(ctx context.Context, user *entity.User) (*entity.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	saved := *user
	saved.ID = int64(len(m.users) + 1)
	saved.CreatedAt = time.Now().Unix()
	saved.UpdatedAt = saved.CreatedAt
	saved.HashedPassword = ""
	m.users = append(m.users, saved)
	return &saved, nil
}
