package users_transport_http

import (
	"net/http"
	core_logger "todo/internal/core/logger"
	core_http_request "todo/internal/core/transport/http/request"
	core_http_response "todo/internal/core/transport/http/response"
)

type CreateUserResponse DTOUserResponse

func (handler *UsersHTTPHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	var request DTOCreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	user, err := handler.usersService.CreateUser(ctx, domainFromDTO(request))

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to create user")

		return
	}

	response := CreateUserResponse(dtoFromDomain(user))

	responseHandler.JSONResponse(response, http.StatusCreated)
}
