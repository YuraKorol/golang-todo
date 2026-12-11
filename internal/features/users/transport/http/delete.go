package users_transport_http

import (
	"net/http"
	core_logger "todo/internal/core/logger"
	core_http_response "todo/internal/core/transport/http/response"
	core_http_utils "todo/internal/core/transport/http/utils"
)

type DeleteUserResponse DTOUserResponse

func (handler *UsersHTTPHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userId, err := core_http_utils.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id path value")
		return
	}

	user, err := handler.usersService.DeleteUser(ctx, *userId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch user")

		return
	}

	response := PatchUserResponse(dtoFromDomain(user))

	responseHandler.JSONResponse(response, http.StatusOK)

}
