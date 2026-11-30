package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	ipamErrors "github.com/luanmateuz/proipam/pkg/errors"
)

func handleError(ctx *gin.Context, err error) {
	_ = ctx.Error(err)

	var statusCode int
	var code string
	var message string
	var details map[string]any

	{
		var e *ipamErrors.NotFoundError
		var e1 *ipamErrors.InternalError
		var e2 *ipamErrors.ConflictError
		var e3 *ipamErrors.ValidationError
		var e4 *ipamErrors.CoreRuleError
		var e5 *ipamErrors.UnauthorizedError
		var e6 *ipamErrors.ForbiddenError
		switch {
		case errors.As(err, &e):
			statusCode = http.StatusNotFound
			code = e.Code()
			message = e.Error()
			details = map[string]any{"id": e.ID, "resource": e.Resource}
		case errors.As(err, &e1):
			statusCode = http.StatusInternalServerError
			code = e1.Code()
			message = "An internal error occurred"
		case errors.As(err, &e2):
			statusCode = http.StatusConflict
			code = e2.Code()
			message = e2.Error()
			details = map[string]any{"resource": e2.Resource}
		case errors.As(err, &e3):
			statusCode = http.StatusBadRequest
			code = e3.Code()
			message = e3.Error()
			if e3.Field != "" {
				details = map[string]any{"field": e3.Field}
			}
		case errors.As(err, &e4):
			statusCode = http.StatusUnprocessableEntity
			code = e4.Code()
			message = e4.Error()
			if e4.Rule != "" {
				details = map[string]any{"rule": e4.Rule}
			}
		case errors.As(err, &e5):
			statusCode = http.StatusUnauthorized
			code = e5.Code()
			message = e5.Error()
		case errors.As(err, &e6):
			statusCode = http.StatusForbidden
			code = e6.Code()
			message = e6.Error()
		default:
			statusCode = http.StatusInternalServerError
			code = "INTERNAL SERVER ERROR"
			message = "An unexpected error occurred"
		}
	}

	ctx.JSON(statusCode, dto.ErrorResponse{
		Error: dto.ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}
