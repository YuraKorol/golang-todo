package users_service

import (
	"context"
	"fmt"
	"todo/internal/core/domain"
	core_http_pagination "todo/internal/core/transport/http/pagination"
)

func (service *UsersService) GetUsers(ctx context.Context, limit *int, offset *int) ([]domain.User, error) {

	if err := core_http_pagination.Validate(limit, offset); err != nil {
		return []domain.User{}, fmt.Errorf("validate pagination: %w", err)
	}

	users, err := service.usersRepository.GetUsers(ctx, limit, offset)

	if err != nil {
		return []domain.User{}, fmt.Errorf("get users: %w", err)
	}

	return users, nil
}
