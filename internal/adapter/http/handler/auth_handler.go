package handler

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	actorctx "github.com/luanmateuz/proipam/internal/usecase/actor"
	"github.com/luanmateuz/proipam/internal/usecase/auth"
	"github.com/luanmateuz/proipam/pkg/errors"
)

const bearerPrefix = "bearer "

type AuthHandler struct {
	enabled          bool
	authenticateUC   *auth.AuthenticateUseCase
	loginUC          *auth.LoginUseCase
	getAdminUC       *auth.GetAdminUseCase
	changePasswordUC *auth.ChangePasswordUseCase
	generateTokenUC  *auth.GenerateAPITokenUseCase
	disableTokenUC   *auth.DisableAPITokenUseCase
}

func NewAdminHandler(enabled bool, authenticateUC *auth.AuthenticateUseCase, loginUC *auth.LoginUseCase, getAdminUC *auth.GetAdminUseCase, changePasswordUC *auth.ChangePasswordUseCase, generateTokenUC *auth.GenerateAPITokenUseCase, disableTokenUC *auth.DisableAPITokenUseCase) *AuthHandler {
	return &AuthHandler{
		enabled:          enabled,
		authenticateUC:   authenticateUC,
		loginUC:          loginUC,
		getAdminUC:       getAdminUC,
		changePasswordUC: changePasswordUC,
		generateTokenUC:  generateTokenUC,
		disableTokenUC:   disableTokenUC,
	}
}

func (h *AuthHandler) RequireAuth(ctx *gin.Context) {
	if h == nil || !h.enabled {
		ctx.Next()
		return
	}

	header := ctx.GetHeader("Authorization")
	if len(header) <= len(bearerPrefix) || !strings.EqualFold(header[:len(bearerPrefix)], bearerPrefix) {
		handleError(ctx, errors.NewUnauthorizedError("missing bearer token"))
		ctx.Abort()

		return
	}

	actor, err := h.authenticateUC.Execute(ctx.Request.Context(), strings.TrimSpace(header[len(bearerPrefix):]))
	if err != nil {
		handleError(ctx, err)
		ctx.Abort()

		return
	}

	ctx.Request = ctx.Request.WithContext(actorctx.With(ctx.Request.Context(), *actor))
	ctx.Next()
}

// Status handles GET /auth/status.
func (h *AuthHandler) Status(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, dto.AuthStatusResponse{Enabled: h.enabled})
}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(ctx *gin.Context) {
	if !h.requireEnabled(ctx) {
		return
	}

	var req dto.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	output, err := h.loginUC.Execute(ctx.Request.Context(), auth.LoginInput{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapSessionToResponse(output))
}

// GetAdmin handles GET /auth/admin.
func (h *AuthHandler) GetAdmin(ctx *gin.Context) {
	if !h.requireEnabled(ctx) {
		return
	}

	output, err := h.getAdminUC.Execute(ctx.Request.Context())
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapAdminToResponse(output))
}

// ChangePassword handler PUT /auth/password.
func (h *AuthHandler) ChangePassword(ctx *gin.Context) {
	if !h.requireEnabled(ctx) {
		return
	}

	var req dto.ChangePassword
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	output, err := h.changePasswordUC.Execute(ctx.Request.Context(), auth.ChangePasswordInput{
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapSessionToResponse(output))
}

// GenerateAPIToken handles POST /auth/api-token.
func (h *AuthHandler) GenerateAPIToken(ctx *gin.Context) {
	if !h.requireEnabled(ctx) {
		return
	}

	output, err := h.generateTokenUC.Execute(ctx.Request.Context())
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, dto.APITokenResponse{
		Token:     output.Token,
		CreatedAt: output.CreatedAt.Format(time.RFC3339),
	})
}

// DisableAPIToken handles DELETE /auth/api-token.
func (h *AuthHandler) DisableAPIToken(ctx *gin.Context) {
	if !h.requireEnabled(ctx) {
		return
	}

	if err := h.disableTokenUC.Execute(ctx.Request.Context()); err != nil {
		handleError(ctx, err)
		return
	}

	ctx.Status(http.StatusNoContent)
}

func (h *AuthHandler) requireEnabled(ctx *gin.Context) bool {
	if h.enabled {
		return true
	}

	handleError(ctx, errors.NewCoreRuleError("auth_disabled", "authentication is disabled, enabled it with auth.enabled"))

	return false
}
