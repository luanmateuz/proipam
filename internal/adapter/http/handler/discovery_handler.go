package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/usecase/discovery"
)

type DiscoveryHandler struct {
	startUC *discovery.StartSubnetDiscoveryUseCase
	getUC   *discovery.GetSubnetDiscoveryUseCase
}

func NewDiscoveryHandler(startUC *discovery.StartSubnetDiscoveryUseCase, getUC *discovery.GetSubnetDiscoveryUseCase) *DiscoveryHandler {
	return &DiscoveryHandler{
		startUC: startUC,
		getUC:   getUC,
	}
}

func (h *DiscoveryHandler) StartSubnetDiscovery(ctx *gin.Context) {
	subnetID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: "id must be a integer",
			},
		})
		return
	}

	output, err := h.startUC.Execute(ctx.Request.Context(), discovery.StartSubnetDiscoveryInput{
		SubnetID: subnetID,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusAccepted, dto.MapStartDiscoveryToResponse(output))
}

func (h *DiscoveryHandler) GetSubnetDiscovery(ctx *gin.Context) {
	subnetID, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: "id must be a integer",
			},
		})
		return
	}

	output, err := h.getUC.Execute(ctx.Request.Context(), discovery.GetSubnetDiscoveryInput{
		SubnetID: subnetID,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusAccepted, dto.MapSubnetDiscoveryToResponse(output))
}
