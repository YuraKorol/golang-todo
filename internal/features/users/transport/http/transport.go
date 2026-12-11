package users_transport_http

import (
	"context"
	"todo/internal/core/domain"
	"uuid"
)

type UsersHTTPHandler struct {
	usersService UsersService
}

type UsersService interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error)
	GetUser(ctx context.Context, userId uuid.UUID) (domain.User, error)
	PatchUser(ctx context.Context, userId uuid.UUID, patch domain.UserPatch) (domain.User, error)
	DeleteUser(ctx context.Context, userId uuid.UUID) (domain.User, error)
}

func NewUsersHTTPHander(usersService UsersService) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
	}
}
