package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/pkg/errors"
)

func handleError(ctx *gin.Context, err error) {
	var statusCode int
	var code string
	var message string
	var details map[string]any

	switch e := err.(type) {
	case *errors.NotFoundError:
		statusCode = http.StatusNotFound
		code = e.Code()
		message = e.Error()
		details = map[string]any{
			"id":       e.ID,
			"resource": e.Resource,
		}
	case *errors.InternalError:
		statusCode = http.StatusInternalServerError
		code = e.Code()
		message = "An internal error occurred"
	case *errors.ConflictError:
		statusCode = http.StatusConflict
		code = e.Code()
		message = e.Error()
		details = map[string]any{
			"resource": e.Resource,
		}
	case *errors.ValidationError:
		statusCode = http.StatusBadRequest
		code = e.Code()
		message = e.Error()
		if e.Field != "" {
			details = map[string]any{
				"field": e.Field,
			}
		}
	case *errors.CoreRuleError:
		statusCode = http.StatusUnprocessableEntity
		code = e.Code()
		message = e.Error()
		if e.Rule != "" {
			details = map[string]any{
				"rule": e.Rule,
			}
		}
	default:
		statusCode = http.StatusInternalServerError
		code = "INTERNAL SERVER ERROR"
		message = "An unexpected error occurred"
	}

	ctx.JSON(statusCode, dto.ErrorResponse{
		Error: dto.ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}
