package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/subnet"
)

// SubnetHandler handles HTTP request for subnet operations
type SubnetHandler struct {
	createUC *subnet.CreateSubnetUseCase
	getUC    *subnet.GetSubnetUseCase
	listUC   *subnet.ListSubnetUseCase
	deleteUC *subnet.DeleteSubnetUseCase
	updateUC *subnet.UpdateSubnetUseCase
}

// NewSubnetHandler creates a new subnet handler
func NewSubnetHandler(createUC *subnet.CreateSubnetUseCase, getUC *subnet.GetSubnetUseCase, listUC *subnet.ListSubnetUseCase, deleteUC *subnet.DeleteSubnetUseCase, updateUC *subnet.UpdateSubnetUseCase) *SubnetHandler {
	return &SubnetHandler{
		createUC: createUC,
		getUC:    getUC,
		listUC:   listUC,
		deleteUC: deleteUC,
		updateUC: updateUC,
	}
}

// CreateSubnet handlers POST /subnets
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

	ctx.JSON(http.StatusCreated, mapSubnetToResponse(output.Subnet))
}

// GetSubnet handles GET /subnets/:id
func (h *SubnetHandler) GetSubnet(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: "id must be a integer",
			},
		})
		return
	}

	input := subnet.GetSubnetInput{
		ID: id,
	}

	output, err := h.getUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, mapSubnetToResponse(output.Subnet))
}

// ListSubnets handles GET /subnets
func (h *SubnetHandler) ListSubnets(ctx *gin.Context) {
	input := subnet.ListSubnetInput{}
	output, err := h.listUC.Execute(ctx, input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	subnets := make([]dto.SubnetResponse, 0)
	if output.Subnets != nil {
		subnets = make([]dto.SubnetResponse, len(output.Subnets))
		for i, subnet := range output.Subnets {
			subnets[i] = mapSubnetToResponse(subnet)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"subnets": subnets,
		"total":   len(subnets),
	})
}

// UpdateSubnet handles PUT /subnets/:id
func (h *SubnetHandler) UpdateSubnet(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: "id must be a integer",
			},
		})
		return
	}

	var req dto.UpdateSubnetRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := subnet.UpdateSubnetInput{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		VlanID:      req.VlanID,
	}

	output, err := h.updateUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, mapSubnetToResponse(output.Subnet))
}

// DeleteSubnet handles DELETE /subnets/:id
func (h *SubnetHandler) DeleteSubnet(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: "id must be a integer",
			},
		})
		return
	}

	input := subnet.DeleteSubnetInput{
		SubnetID: id,
	}

	_, err = h.deleteUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}

func mapSubnetToResponse(subnet *entity.Subnet) dto.SubnetResponse {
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
