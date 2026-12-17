package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/usecase/subnet"
)

// SubnetHandler handles HTTP request for subnet operations.
type SubnetHandler struct {
	createUC *subnet.CreateSubnetUseCase
	getUC    *subnet.GetSubnetUseCase
	listUC   *subnet.ListSubnetUseCase
	deleteUC *subnet.DeleteSubnetUseCase
	updateUC *subnet.UpdateSubnetUseCase
}

// NewSubnetHandler creates a new subnet handler.
func NewSubnetHandler(createUC *subnet.CreateSubnetUseCase, getUC *subnet.GetSubnetUseCase, listUC *subnet.ListSubnetUseCase, deleteUC *subnet.DeleteSubnetUseCase, updateUC *subnet.UpdateSubnetUseCase) *SubnetHandler {
	return &SubnetHandler{
		createUC: createUC,
		getUC:    getUC,
		listUC:   listUC,
		deleteUC: deleteUC,
		updateUC: updateUC,
	}
}

// CreateSubnet handlers POST /subnets.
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

	ctx.JSON(http.StatusCreated, dto.MapSubnetToResponse(output.Subnet))
}

// GetSubnet handles GET /subnets/:id.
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

	ctx.JSON(http.StatusOK, dto.MapSubnetDetailResponse(output))
}

// func (h *SubnetHandler) GetSubnet(ctx *gin.Context) {
// 	networkIDStr := ctx.Query("networkId")
// 	limitStr := ctx.DefaultQuery("limit", "10")
// 	pageStr := ctx.DefaultQuery("page", "1")
//
// 	var networkID int
// 	var err error
//
// 	if networkIDStr != "" {
// 		networkID, err = strconv.Atoi(networkIDStr)
// 		if err != nil {
// 			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
// 				Error: dto.ErrorDetail{
// 					Code:    "VALIDATION_ERROR",
// 					Message: "networkId must be an integer",
// 				},
// 			})
// 			return
// 		}
// 	}
//
// 	limit, err := strconv.Atoi(limitStr)
// 	if err != nil || limit < 1 || limit > 100 {
// 		limit = 10
// 	}
//
// 	page, err := strconv.Atoi(pageStr)
// 	if err != nil || page < 1 {
// 		page = 1
// 	}
//
// 	input := subnet.ListSubnetInput{
// 		NetworkID: networkID,
// 		Page:      page,
// 		Limit:     limit,
// 	}
// 	output, err := h.listUC.Execute(ctx, input)
// 	if err != nil {
// 		handleError(ctx, err)
// 		return
// 	}
//
// 	subnets := make([]dto.SubnetResponse, 0)
// 	if output.Subnets != nil {
// 		subnets = make([]dto.SubnetResponse, len(output.Subnets))
// 		for i, subnet := range output.Subnets {
// 			subnets[i] = mapSubnetToResponse(subnet)
// 		}
// 	}
//
// 	ctx.JSON(http.StatusOK, gin.H{
// 		"subnets": subnets,
// 		"total":   output.Total,
// 	})
// }

// ListSubnets handles GET /subnets.
func (h *SubnetHandler) ListSubnets(ctx *gin.Context) {
	networkIDStr := ctx.Query("networkId")
	limitStr := ctx.DefaultQuery("limit", "10")
	pageStr := ctx.DefaultQuery("page", "1")

	var networkID int
	var err error

	if networkIDStr != "" {
		networkID, err = strconv.Atoi(networkIDStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error: dto.ErrorDetail{
					Code:    "VALIDATION_ERROR",
					Message: "networkId must be an integer",
				},
			})
			return
		}
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	input := subnet.ListSubnetInput{
		NetworkID: networkID,
		Page:      page,
		Limit:     limit,
	}
	output, err := h.listUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	subnets := make([]dto.SubnetSummaryResponse, 0)
	if output.Subnets != nil {
		subnets = make([]dto.SubnetSummaryResponse, len(output.Subnets))
		for i, subnetSummary := range output.Subnets {
			subnets[i] = dto.MapSubnetSummaryToResponse(subnetSummary)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"subnets": subnets,
		"total":   output.Total,
	})
}

// UpdateSubnet handles PUT /subnets/:id.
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

	ctx.JSON(http.StatusOK, dto.MapSubnetToResponse(output.Subnet))
}

// DeleteSubnet handles DELETE /subnets/:id.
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
