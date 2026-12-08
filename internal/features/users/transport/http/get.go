package users_transport_http

import (
	"net/http"
	core_logger "todo/internal/core/logger"
	core_http_pagination "todo/internal/core/transport/http/pagination"
	core_http_response "todo/internal/core/transport/http/response"
)

type GetUsersResponse []DTOUserResponse

func (handler *UsersHTTPHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)
	limit, offset, err := core_http_pagination.GetLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to parse pagination query params")
		return
	}

	userDomains, err := handler.usersService.GetUsers(ctx, limit, offset)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get users")

		return
	}

	responseHandler.JSONResponse(GetUsersResponse(dtosFromDomains(userDomains)), http.StatusOK)
}
