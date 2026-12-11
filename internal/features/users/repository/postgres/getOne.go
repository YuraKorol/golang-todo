package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"todo/internal/core/domain"
	core_logger "todo/internal/core/logger"
	core_postgres_pool "todo/internal/core/repository/postgres/pool"
	"uuid"

	"go.uber.org/zap"
)

func (repository *UsersRepository) GetUser(
	ctx context.Context,
	userId uuid.UUID,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository.pool.OperationTimeout())
	log := core_logger.FromContext(ctx)
	defer cancel()

	query := `
		SELECT id, version, full_name, phone_number FROM todo.users
		WHERE id=$1
	`

	row := repository.pool.QueryRow(ctx, query, userId)

	var userModel UserModel
	err := row.Scan(&userModel.Id, &userModel.Version, &userModel.FullName, &userModel.PhoneNumber)
	log.Debug("USER MODEL", zap.Any("userModel", userModel))
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.User{}, fmt.Errorf("fail scan: %w", err)
		}
	}

	userDomain := domain.NewUser(userModel.Id, userModel.Version, userModel.FullName, userModel.PhoneNumber)
	return userDomain, nil
}
