package users_service

import (
	"context"
	"fmt"
	"todo/internal/core/domain"
	"uuid"
)

func (service *UsersService) GetUser(ctx context.Context, userId uuid.UUID) (domain.User, error) {
	user, err := service.usersRepository.GetUser(ctx, userId)

	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	return user, nil
}
