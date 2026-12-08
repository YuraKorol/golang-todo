package users_postgres_repository

import (
	"context"
	"fmt"
	"todo/internal/core/domain"
	"uuid"
)

func (repository *UsersRepository) CreateUser(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository.pool.OperationTimeout())
	defer cancel()

	id := uuid.NewV7()

	query := `
		INSERT INTO todo.users (id, full_name, phone_number)
		VALUES ($1, $2, $3)
		RETURNING id, version, full_name, phone_number
	`

	row := repository.pool.QueryRow(ctx, query, id, user.FullName, user.PhoneNumber)

	var userModel UserModel
	if err := row.Scan(&userModel.Id, &userModel.Version, &userModel.FullName, &userModel.PhoneNumber); err != nil {
		return domain.User{}, fmt.Errorf("fail scan: %w", err)
	}

	return domain.NewUser(userModel.Id, userModel.Version, userModel.FullName, userModel.PhoneNumber), nil
}
