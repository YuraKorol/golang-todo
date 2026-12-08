package core_http_utils

import (
	"fmt"
	"net/http"
	core_errors "todo/internal/core/errors"
	"uuid"
)

func GetUUIDPathValue(r *http.Request, key string) (*uuid.UUID, error) {
	pathValue := r.PathValue(key)

	if pathValue == "" {
		return nil, fmt.Errorf("path value cannot be empty: %w", core_errors.ErrInvalidArgument)
	}

	parsedPathValue, err := uuid.Parse(pathValue)

	if err != nil {
		return nil, fmt.Errorf("path value is not UUID: %w", core_errors.ErrInvalidArgument)
	}

	return &parsedPathValue, nil
}
