package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/domain"
	"github.com/luanmateuz/proipam/internal/usecase/organization"
)

type OrganizationHandler struct {
	createUC *organization.CreateOrganizationUseCase
}

func NewOrganizationHandler(createUC *organization.CreateOrganizationUseCase) *OrganizationHandler {
	return &OrganizationHandler{
		createUC: createUC,
	}
}

func (h *OrganizationHandler) CreateOrganization(ctx *gin.Context) {
	var req dto.OrganizationRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, err.Error())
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
		panic(err)
	}

	ctx.JSON(http.StatusCreated, mapOrganizationToResponse(output.Organization))
}

func mapOrganizationToResponse(org *domain.Organization) dto.OrganizationResponse {
	return dto.OrganizationResponse{
		ID:          org.ID,
		Name:        org.Name,
		Code:        org.Code,
		Description: org.Description,
		Contact:     org.Contact,
		Active:      org.Active,
		CreatedAt:   org.CreatedAt.Format("2006-01-02T15:04"),
		UpdatedAt:   org.UpdatedAt.Format("2006-01-02T15:04"),
	}
}
