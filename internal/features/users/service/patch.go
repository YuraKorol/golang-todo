package users_service

import (
	"context"
	"fmt"
	"todo/internal/core/domain"
	"uuid"
)

func (service *UsersService) PatchUser(ctx context.Context, userId uuid.UUID, patch domain.UserPatch) (domain.User, error) {
	user, err := service.usersRepository.GetUser(ctx, userId)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}

	if err := user.ApplyPatch(patch); err != nil {
		return domain.User{}, fmt.Errorf("apply patch user: %w", err)
	}

	patchedUser, err := service.usersRepository.PatchUser(ctx, userId, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}

	return patchedUser, nil
}
