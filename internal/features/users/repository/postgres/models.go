package users_postgres_repository

import (
	"uuid"
)

type UserModel struct {
	Id          uuid.UUID
	Version     int64
	FullName    string
	PhoneNumber *string
}
