package users_transport_http

import (
	"net/http"
	"todo/internal/core/domain"
	core_logger "todo/internal/core/logger"
	core_http_request "todo/internal/core/transport/http/request"
	core_http_response "todo/internal/core/transport/http/response"
	core_http_utils "todo/internal/core/transport/http/utils"
)

type PatchUserResponse DTOUserResponse

func (handler *UsersHTTPHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userId, err := core_http_utils.GetUUIDPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid id path value")
		return
	}

	var request DTOPatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userPatch := userPatchFromRequest(request)

	user, err := handler.usersService.PatchUser(ctx, *userId, userPatch)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch user")

		return
	}

	response := PatchUserResponse(dtoFromDomain(user))

	responseHandler.JSONResponse(response, http.StatusOK)

}

func userPatchFromRequest(request DTOPatchUserRequest) domain.UserPatch {
	return domain.UserPatch{
		FullName:    request.FullName.ToDomain(),
		PhoneNumber: request.PhoneNumber.ToDomain(),
	}
}
