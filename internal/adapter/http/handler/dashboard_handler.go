package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/usecase/dashboard"
)

// DashboardHandler serves the summary of the first screen of the interface.
type DashboardHandler struct {
	getUC *dashboard.GetDashboardUseCase
}

func NewDashboardHandler(getUC *dashboard.GetDashboardUseCase) *DashboardHandler {
	return &DashboardHandler{getUC: getUC}
}

func (h *DashboardHandler) GetDashboard(ctx *gin.Context) {
	output, err := h.getUC.Execute(ctx.Request.Context())
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapDashboardToResponse(output))
}
