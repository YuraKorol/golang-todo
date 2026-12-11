package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"todo/internal/core/domain"
	core_postgres_pool "todo/internal/core/repository/postgres/pool"
	"uuid"
)

func (repository *UsersRepository) DeleteUser(
	ctx context.Context,
	userId uuid.UUID,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository.pool.OperationTimeout())
	defer cancel()

	query := `
		DELETE FROM todo.users
		WHERE id=$1
		RETURNING id, version, full_name, phone_number
	`

	row := repository.pool.QueryRow(ctx, query, userId)

	var userModel UserModel
	err := row.Scan(&userModel.Id, &userModel.Version, &userModel.FullName, &userModel.PhoneNumber)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.User{}, fmt.Errorf("fail scan: %w", err)
		}
	}

	userDomain := domain.NewUser(userModel.Id, userModel.Version, userModel.FullName, userModel.PhoneNumber)
	return userDomain, nil
}
