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
	allocateUC *ip.AllocateIPUseCase
	releaseUC  *ip.ReleaseIPUseCase
	listUC     *ip.ListIPUseCase
}

func NewIPHandler(allocateUC *ip.AllocateIPUseCase, releaseUC *ip.ReleaseIPUseCase, listUC *ip.ListIPUseCase) *IPHandler {
	return &IPHandler{
		allocateUC: allocateUC,
		releaseUC:  releaseUC,
		listUC:     listUC,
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

	ctx.JSON(http.StatusCreated, mapIPToResponse(output.IP))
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
			print(err)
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

	output, err := h.listUC.Execute(ctx, input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	allocations := make([]dto.AllocationSummaryResponse, len(output.IPs))
	for i, allocationSummary := range output.IPs {
		allocations[i] = toAllocationSummaryResponse(allocationSummary)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"allocations": allocations,
		"total":       output.Total,
	})
}

func mapIPToResponse(ip *entity.IP) dto.AllocateIPResponse {
	return dto.AllocateIPResponse{
		ID:         ip.ID,
		SubnetID:   ip.SubnetID,
		IPAddress:  ip.IPAddress,
		MACAddress: ip.MACAddress,
		Status:     string(ip.Status),
		Hostname:   ip.Hostname,
		Note:       ip.Note,
		CreatedAt:  ip.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  ip.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func toAllocationSummaryResponse(ip *ip.AllocationSummary) dto.AllocationSummaryResponse {
	return dto.AllocationSummaryResponse{
		Allocation: mapIPToResponse(ip.Allocation),
		Subnet:     dto.MapSubnetToResponse(ip.Subnet),
	}
}
