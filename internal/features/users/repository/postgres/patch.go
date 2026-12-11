package users_postgres_repository

import (
	"context"
	"errors"
	"fmt"
	"todo/internal/core/domain"
	core_errors "todo/internal/core/errors"
	core_postgres_pool "todo/internal/core/repository/postgres/pool"
	"uuid"
)

func (repository *UsersRepository) PatchUser(ctx context.Context, userId uuid.UUID, user domain.User) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository.pool.OperationTimeout())
	defer cancel()

	query := `
		UPDATE todo.users
		SET full_name=$2, phone_number=$3, version=version+1
		WHERE id=$1 AND version=$4
		RETURNING id, version, full_name, phone_number
	`

	row := repository.pool.QueryRow(ctx, query, userId, user.FullName, user.PhoneNumber, user.Version)

	var userModel UserModel
	err := row.Scan(&userModel.Id, &userModel.Version, &userModel.FullName, &userModel.PhoneNumber)
	if err != nil {
		if errors.Is(err, core_postgres_pool.ErrNoRows) {
			return domain.User{}, fmt.Errorf("user with ID='%d' concurently accessed: %w", userId, core_errors.ErrConflict)
		}
		return domain.User{}, fmt.Errorf("fail scan: %w", err)
	}

	return domain.NewUser(userModel.Id, userModel.Version, userModel.FullName, userModel.PhoneNumber), nil
}
