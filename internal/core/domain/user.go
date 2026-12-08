package domain

import (
	"fmt"
	"regexp"
	core_errors "todo/internal/core/errors"
	"uuid"
)

type User struct {
	Id          uuid.UUID `json:"id"`
	Version     int64     `json:"version"`
	FullName    string    `json:"full_name"`
	PhoneNumber *string   `json:"phone_number"`
}

func NewUser(id uuid.UUID, version int64, fullName string, phoneNumber *string) User {
	return User{
		Id:          id,
		Version:     version,
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}
func NewUserUninitialized(fullName string, phoneNumber *string) User {
	return NewUser(
		UninitializedId,
		UninitializedVersion,
		fullName,
		phoneNumber,
	)
}

func (user *User) Validate() error {
	fullNameLength := len([]rune(user.FullName))
	if fullNameLength < 3 || fullNameLength > 100 {
		return fmt.Errorf("invalid length `fullName`: len %d: %w:", fullNameLength, core_errors.ErrInvalidArgument)
	}
	if user.PhoneNumber != nil {
		phoneNumberLength := len([]rune(*user.PhoneNumber))
		if phoneNumberLength < 10 || phoneNumberLength > 15 {
			return fmt.Errorf("invalid length `phoneNumber`: len %d: %w:", phoneNumberLength, core_errors.ErrInvalidArgument)
		}

		phoneNumberRegExp := regexp.MustCompile(`^\+[0-9]+$`)

		if !phoneNumberRegExp.MatchString(*user.PhoneNumber) {
			return fmt.Errorf("validate: invalid `phoneNumber` format: %w", core_errors.ErrInvalidArgument)
		}

	}

	return nil
}

type UserPatch struct {
	FullName    Nullable[string]
	PhoneNumber Nullable[string]
}

func (p *UserPatch) Validate() error {
	if p.FullName.Set && p.FullName.Value == nil {
		return fmt.Errorf("FullName can't be patched to NULL: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

func (u *User) ApplyPatch(patch UserPatch) error {
	if err := patch.Validate(); err != nil {
		return fmt.Errorf("validate user patch: %w", err)
	}

	tmp := *u

	if patch.FullName.Set {
		tmp.FullName = *patch.FullName.Value
	}

	if patch.PhoneNumber.Set {
		tmp.PhoneNumber = patch.PhoneNumber.Value
	}

	if err := tmp.Validate(); err != nil {
		return fmt.Errorf("validate patched user: %w", err)
	}

	*u = tmp
	return nil
}
