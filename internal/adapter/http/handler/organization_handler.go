package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/organization"
)

// OrganizationHandler handles HTTP request for organization operations.
type OrganizationHandler struct {
	createUC *organization.CreateOrganizationUseCase
	getUC    *organization.GetOrganizationUseCase
	listUC   *organization.ListOrganizationUseCase
	updateUC *organization.UpdateOrganizationUseCase
	deleteUC *organization.DeleteOrganizationUseCase
}

// NewOrganizationHandler creates a new organization handler.
func NewOrganizationHandler(createUC *organization.CreateOrganizationUseCase, getUC *organization.GetOrganizationUseCase, listUC *organization.ListOrganizationUseCase, updateUC *organization.UpdateOrganizationUseCase, deleteUC *organization.DeleteOrganizationUseCase) *OrganizationHandler {
	return &OrganizationHandler{
		createUC: createUC,
		getUC:    getUC,
		listUC:   listUC,
		updateUC: updateUC,
		deleteUC: deleteUC,
	}
}

// CreateOrganization handles POST /organizations.
func (h *OrganizationHandler) CreateOrganization(ctx *gin.Context) {
	var req dto.OrganizationRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := organization.CreateOrganizationInput{
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Contact:     req.Contact,
	}

	output, err := h.createUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, mapOrganizationToResponse(output.Organization))
}

// GetOrganization handles GET /organizations/:id.
func (h *OrganizationHandler) GetOrganization(ctx *gin.Context) {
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

	input := organization.GetOrganizationInput{
		ID: id,
	}

	output, err := h.getUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, mapOrganizationToResponse(output.Organization))
}

// ListOrganizations handles GET /organizations.
func (h *OrganizationHandler) ListOrganizations(ctx *gin.Context) {
	activeOnly := ctx.Query("active") == "true"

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

	input := organization.ListOrganizationInput{
		ActiveOnly: activeOnly,
		Page:       page,
		Limit:      limit,
	}

	output, err := h.listUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	organizations := make([]dto.OrganizationResponse, 0)
	if output.Organizations != nil {
		organizations = make([]dto.OrganizationResponse, len(output.Organizations))
		for i, org := range output.Organizations {
			organizations[i] = mapOrganizationToResponse(org)
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"organizations": organizations,
		"total":         output.Total,
	})
}

// UpdateOrganization handles POST /organizations/:id.
func (h *OrganizationHandler) UpdateOrganization(ctx *gin.Context) {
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

	var req dto.OrganizationRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "VALIDATION_ERROR",
				Message: err.Error(),
			},
		})
		return
	}

	input := organization.UpdateOrganizationInput{
		ID:          id,
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Contact:     req.Contact,
	}

	output, err := h.updateUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, mapOrganizationToResponse(output.Organization))
}

// DeleteOrganization handles DELETE /organizations/:id.
func (h *OrganizationHandler) DeleteOrganization(ctx *gin.Context) {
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

	input := organization.DeleteOrganizationInput{
		ID: id,
	}

	_, err = h.deleteUC.Execute(ctx.Request.Context(), input)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}

// mapOrganizationToResponse maps an organization entity to response DTO.
func mapOrganizationToResponse(org *entity.Organization) dto.OrganizationResponse {
	return dto.OrganizationResponse{
		ID:          org.ID,
		Name:        org.Name,
		Code:        org.Code,
		Description: org.Description,
		Contact:     org.Contact,
		Active:      org.Active,
		CreatedAt:   org.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   org.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
