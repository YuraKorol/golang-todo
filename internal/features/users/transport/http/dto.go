package users_transport_http

import (
	"fmt"
	"strings"
	"todo/internal/core/domain"
	core_http_types "todo/internal/core/transport/http/types"
	"uuid"
)

type DTOUserResponse struct {
	Id          uuid.UUID `json:"id"`
	Version     int64     `json:"version"`
	FullName    string    `json:"full_name"`
	PhoneNumber *string   `json:"phone_number"`
}

type DTOCreateUserRequest struct {
	FullName    string  `json:"full_name" validate:"required,min=3,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+"`
}

type DTOGetUserRequest struct {
	Id uuid.UUID `json:"id" validate:"uuid"`
}

type DTOPatchUserRequest struct {
	FullName    core_http_types.Nullable[string] `json:"full_name"`
	PhoneNumber core_http_types.Nullable[string] `json:"phone_number"`
}

func (r *DTOPatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("`FullName` can't be NULL")
		}

		fullNameLen := len([]rune(*r.FullName.Value))
		if fullNameLen < 3 || fullNameLen > 100 {
			return fmt.Errorf("`FullName` must be between 3 and 100 characters")
		}
	}

	if r.PhoneNumber.Set {
		if r.PhoneNumber.Value != nil {
			phoneNumberLen := len([]rune(*r.PhoneNumber.Value))
			if phoneNumberLen < 10 || phoneNumberLen > 15 {
				return fmt.Errorf("`PhoneNumber` must be between 10 and 15 characters")
			}

			if !strings.HasPrefix(*r.PhoneNumber.Value, "+") {
				return fmt.Errorf("`PhoneNumber` must startswith +")
			}
		}
	}

	return nil
}

func domainFromDTO(dto DTOCreateUserRequest) domain.User {
	return domain.NewUserUninitialized(dto.FullName, dto.PhoneNumber)
}

func dtoFromDomain(user domain.User) DTOUserResponse {
	return DTOUserResponse{
		Id:          user.Id,
		Version:     user.Version,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
	}
}

func dtosFromDomains(users []domain.User) []DTOUserResponse {
	var dtos = make([]DTOUserResponse, len(users))

	for index, user := range users {
		dtos[index] = dtoFromDomain(user)
	}

	return dtos
}
