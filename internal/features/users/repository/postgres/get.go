package users_postgres_repository

import (
	"context"
	"fmt"
	"todo/internal/core/domain"
)

func (repository *UsersRepository) GetUsers(
	ctx context.Context,
	limit *int,
	offset *int,
) ([]domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, repository.pool.OperationTimeout())
	defer cancel()

	query := `
		SELECT id, version, full_name, phone_number
		FROM todo.users
		ORDER BY id ASC
		LIMIT $1 OFFSET $2
	`

	rows, err := repository.pool.Query(ctx, query, limit, offset)

	if err != nil {
		return []domain.User{}, fmt.Errorf("fail query: %w", err)
	}
	defer rows.Close()

	usersDomain := make([]domain.User, 0)
	for rows.Next() {
		var userModel UserModel
		err := rows.Scan(&userModel.Id, &userModel.Version, &userModel.FullName, &userModel.PhoneNumber)
		if err != nil {
			return []domain.User{}, fmt.Errorf("fail scan: %w", err)
		}

		usersDomain = append(usersDomain, domain.NewUser(userModel.Id, userModel.Version, userModel.FullName, userModel.PhoneNumber))
	}

	if rows.Err() != nil {
		return []domain.User{}, fmt.Errorf("next rows: %w", err)
	}

	return usersDomain, nil
}
