package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/ip"
)

type IPHandler struct {
	allocateUC      *ip.AllocateIPUseCase
	releaseUC       *ip.ReleaseIPUseCase
	listUC          *ip.ListIPUseCase
	getUC           *ip.GetIPUseCase
	updateUC        *ip.UpdateIPUseCase
	listSubnetIPsUC *ip.ListSubnetIPsUseCase
}

func NewIPHandler(allocateUC *ip.AllocateIPUseCase, releaseUC *ip.ReleaseIPUseCase, listUC *ip.ListIPUseCase, getUC *ip.GetIPUseCase, updateUC *ip.UpdateIPUseCase, listSubnetIPsUC *ip.ListSubnetIPsUseCase) *IPHandler {
	return &IPHandler{
		allocateUC:      allocateUC,
		releaseUC:       releaseUC,
		listUC:          listUC,
		getUC:           getUC,
		updateUC:        updateUC,
		listSubnetIPsUC: listSubnetIPsUC,
	}
}

// AllocateIP handles POST /ips.
func (h *IPHandler) AllocateIP(ctx *gin.Context) {
	var req dto.AllocateIPRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := ip.AllocateIPInput{
		SubnetID:   req.SubnetID,
		IPAddress:  req.IPAddress,
		MACAddress: req.MACAddress,
		Status:     entity.AllocationStatus(req.Status),
		Hostname:   req.Hostname,
		Note:       req.Note,
	}

	output, err := h.allocateUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, dto.MapIPToResponse(output.IP))
}

// ReleaseIP handles DELETE /ips/:id.
func (h *IPHandler) ReleaseIP(ctx *gin.Context) {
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

	input := ip.ReleaseIPInput{
		ID: id,
	}

	_, err = h.releaseUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}

// ListIPs handles GET /ips.
func (h *IPHandler) ListIPs(ctx *gin.Context) {
	subnetIDStr := ctx.Query("subnetId")
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	var subnetID int
	var err error

	if subnetIDStr == "" {
		subnetID = 0
	} else {
		subnetID, err = strconv.Atoi(subnetIDStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error: dto.ErrorDetail{
					Code:    "VALIDATION_ERROR",
					Message: "id must be a integer",
				},
			})
			return
		}
	}

	input := ip.ListIPInput{
		SubnetID: subnetID,
		Page:     page,
		Limit:    limit,
	}

	output, err := h.listUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	allocations := make([]dto.AllocationSummaryResponse, len(output.IPs))
	for i, allocationSummary := range output.IPs {
		allocations[i] = dto.ToAllocationSummaryResponse(allocationSummary)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"allocations": allocations,
		"total":       output.Total,
	})
}

// GetIP handles DELETE /ips/:id.
func (h *IPHandler) GetIP(ctx *gin.Context) {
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

	input := ip.GetIPInput{
		ID: id,
	}

	output, err := h.getUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.ToAllocationIPDetailResponse(output))
}

// UpIP handles PUT /ips/:id.
func (h *IPHandler) UpdateIP(ctx *gin.Context) {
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

	var req dto.UpdateIPRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := ip.UpdateIPInput{
		ID:         id,
		IPAddress:  req.IPAddress,
		MACAddress: req.MACAddress,
		Status:     entity.AllocationStatus(req.Status),
		Hostname:   req.Hostname,
		Note:       req.Note,
	}
	output, err := h.updateUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapIPToResponse(output.IP))
}

// ListSubnetIPs handles GET /subnets/:id/ips.
func (h *IPHandler) ListSubnetIPs(ctx *gin.Context) {
	subnetIDStr := ctx.Param("id")
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "10")

	page, _ := strconv.Atoi(pageStr)
	limit, _ := strconv.Atoi(limitStr)

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	var subnetID int
	var err error

	if subnetIDStr == "" {
		subnetID = 0
	} else {
		subnetID, err = strconv.Atoi(subnetIDStr)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
				Error: dto.ErrorDetail{
					Code:    "VALIDATION_ERROR",
					Message: "id must be a integer",
				},
			})
			return
		}
	}

	input := ip.ListSubnetIPsInput{
		SubnetID: subnetID,
		Page:     page,
		Limit:    limit,
	}

	output, err := h.listSubnetIPsUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapSubnetIPAddressesToResponse(output))
}
