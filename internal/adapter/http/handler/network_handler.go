package handler

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/network"
)

// NetworkHandler handles HTTP request for network operations
type NetworkHandler struct {
	createUC *network.CreateNetworkUseCase
	getUC    *network.GetNetworkUseCase
	listUC   *network.ListNetworkUseCase
	deleteUC *network.DeleteNetworkUseCase
	updateUC *network.UpdateNetworkUseCase
}

// NewNetworkHandler creates a new network handler
func NewNetworkHandler(createUC *network.CreateNetworkUseCase, getUC *network.GetNetworkUseCase, listUC *network.ListNetworkUseCase, deleteUC *network.DeleteNetworkUseCase, updateUC *network.UpdateNetworkUseCase) *NetworkHandler {
	return &NetworkHandler{
		createUC: createUC,
		getUC:    getUC,
		listUC:   listUC,
		deleteUC: deleteUC,
		updateUC: updateUC,
	}
}

// CreateNetwork handles POST /networks
func (h *NetworkHandler) CreateNetwork(ctx *gin.Context) {
	var req dto.NetworkRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := network.CreateNetworkInput{
		OrganizationID: req.OrganizationID,
		Network:        req.Network,
		CIDR:           req.CIDR,
		Description:    req.Description,
		Tags:           req.Tags,
	}

	output, err := h.createUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		log.Println(err)
		handleError(ctx, err)
		return
	}

	networkResponse := mapNetworkToResponse(output.Network)
	// TODO: Add OrganizationName in networkResponse
	ctx.JSON(http.StatusCreated, networkResponse)
}

// GetNetwork handles GET /networks/:id
func (h *NetworkHandler) GetNetwork(ctx *gin.Context) {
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

	input := network.GetNetworkInput{
		ID: id,
	}

	output, err := h.getUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, mapNetworkToResponse(output.Network))
}

// ListNetworks handles GET /networks
func (h *NetworkHandler) ListNetworks(ctx *gin.Context) {
	limit, err := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 10
	}
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	input := network.ListNetworkInput{
		Limit: limit,
		Page:  page,
	}

	output, err := h.listUC.Execute(ctx, input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	networks := make([]dto.NetworkResponse, 0)
	if output.Networks != nil {
		networks = make([]dto.NetworkResponse, len(output.Networks))
		for i, network := range output.Networks {
			networks[i] = mapNetworkToResponse(network)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"networks": networks,
		"total":    output.Total,
	})
}

// UpdateNetwork handles PUT /networks/:id
func (h *NetworkHandler) UpdateNetwork(ctx *gin.Context) {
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

	var req dto.UpdateNetworkRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := network.UpdateNetworkInput{
		ID:          id,
		Description: req.Description,
		Tags:        req.Tags,
	}

	output, err := h.updateUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	response := mapNetworkToResponse(output.Network)
	ctx.JSON(http.StatusOK, response)
}

// DeleteNetwork handles DELETE /networks/:id
func (h *NetworkHandler) DeleteNetwork(ctx *gin.Context) {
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

	input := network.DeleteNetworkInput{
		ID: id,
	}

	_, err = h.deleteUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}

// mapNetworkToResponse maps an organization entity to response DTO
func mapNetworkToResponse(network *entity.Network) dto.NetworkResponse {
	return dto.NetworkResponse{
		ID:               network.ID,
		OrganizationID:   network.OrganizationID,
		Network:          network.Network,
		BroadcastAddress: network.GetBroadcastAddress(), // TODO: move to statics block (impl. temporary)
		CIDR:             network.CIDR,
		CIDRNotation:     network.GetCIDRNotation(),
		Description:      network.Description,
		Tags:             network.Tags,
		CreatedAt:        network.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        network.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
