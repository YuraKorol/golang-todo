package users_service

import (
	"context"
	"fmt"
	"todo/internal/core/domain"
)

func (service *UsersService) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {

	if err := user.Validate(); err != nil {
		return domain.User{}, fmt.Errorf("validate user domain: %w", err)
	}

	newUser, err := service.usersRepository.CreateUser(ctx, user)

	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return newUser, nil
}
