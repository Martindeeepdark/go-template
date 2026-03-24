package user

import "go-template/internal/domain/user/entity"

type CreateUserRequest struct {
	Username string
	Nickname string
	Email    string
	Phone    string
	Avatar   string
	Password string
}

func (r *CreateUserRequest) ToEntity() *entity.User {
	return &entity.User{
		Username: r.Username,
		Nickname: r.Nickname,
		Email:    entity.Email(r.Email),
		Phone:    entity.Phone(r.Phone),
		Avatar:   r.Avatar,
	}
}

type CreateUserResponse struct {
	ID        int64
	Username  string
	Nickname  string
	Email     string
	Phone     string
	Avatar    string
	Status    int32
	CreatedAt int64
	UpdatedAt int64
}

func newUserResponse(u *entity.User) *CreateUserResponse {
	return &CreateUserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Nickname:  u.Nickname,
		Email:     string(u.Email),
		Phone:     string(u.Phone),
		Avatar:    u.Avatar,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
