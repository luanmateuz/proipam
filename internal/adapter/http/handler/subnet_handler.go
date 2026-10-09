package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/usecase/subnet"
)

// SubnetHandler handles HTTP request for subnet operations
type SubnetHandler struct {
	createUC *subnet.CreateSubnetUseCase
}

func NewSubnetHandler(createUC *subnet.CreateSubnetUseCase) *SubnetHandler {
	return &SubnetHandler{
		createUC: createUC,
	}
}

func (h *SubnetHandler) CreateSubnet(ctx *gin.Context) {
	var req dto.CreateSubnetRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := subnet.CreateSubnetInput{
		NetworkID:   req.NetworkID,
		Network:     req.Network,
		CIDR:        req.CIDR,
		Name:        req.Name,
		Description: req.Description,
		VlanID:      req.VlanID,
	}

	output, err := h.createUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, mapSubnetResponse(output.Subnet))
}

func mapSubnetResponse(subnet *domain.Subnet) dto.SubnetResponse {
	return dto.SubnetResponse{
		ID:           subnet.ID,
		NetworkID:    subnet.NetworkID,
		Name:         subnet.Name,
		Network:      subnet.Network,
		CIDR:         subnet.CIDR,
		CIDRNotation: subnet.GetCIDRNotation(),
		Description:  subnet.Description,
		VlanID:       subnet.VlanID,
		CreatedAt:    subnet.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    subnet.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
