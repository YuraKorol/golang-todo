package core_http_pagination

import (
	"fmt"
	"net/http"
	core_errors "todo/internal/core/errors"
	core_http_utils "todo/internal/core/transport/http/utils"
)

func GetLimitOffsetQueryParams(r *http.Request) (*int, *int, error) {
	limit, err := core_http_utils.GetIntQueryParam(r, "limit")

	if err != nil {
		return nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	offset, err := core_http_utils.GetIntQueryParam(r, "offset")

	if err != nil {
		return nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return limit, offset, nil
}

func Validate(limit *int, offset *int) error {

	if limit != nil && *limit < 0 {
		return fmt.Errorf("limit cannot be less than 0: %w", core_errors.ErrInvalidArgument)
	}

	if offset != nil && *offset < 0 {
		return fmt.Errorf("offset cannot be less than 0: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}
