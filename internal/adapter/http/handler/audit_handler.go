package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
)

type AuditHandler struct {
	listUC *audit.ListEventsUseCase
	getUC  *audit.GetEventUseCase
}

func NewAuditHandler(listUC *audit.ListEventsUseCase, getUC *audit.GetEventUseCase) *AuditHandler {
	return &AuditHandler{
		listUC: listUC,
		getUC:  getUC,
	}
}

// ListEvents handles GET /audit?resourceType=&resourceId=&action=&page=&limit=.
func (h *AuditHandler) ListEvents(ctx *gin.Context) {
	resourceID, ok := optionalInt(ctx, "resourceId")
	if !ok {
		return
	}

	page, ok := optionalInt(ctx, "page")
	if !ok {
		return
	}

	limit, ok := optionalInt(ctx, "limit")
	if !ok {
		return
	}

	output, err := h.listUC.Execute(ctx.Request.Context(), audit.ListEventsInput{
		ResourceType: entity.AuditResourceType(ctx.Query("resourceType")),
		ResourceID:   resourceID,
		Action:       entity.AuditAction(ctx.Query("action")),
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapAuditEventsToListResponse(output))
}

// GetEvent handles GET /audit/:id.
func (h *AuditHandler) GetEvent(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		writeValidationError(ctx, "id must be a integer")
		return
	}

	event, err := h.getUC.Execute(ctx.Request.Context(), id)
	if err != nil {
		handleError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, dto.MapAuditEventToDetailResponse(event))
}

func optionalInt(ctx *gin.Context, name string) (int, bool) {
	raw := ctx.Query(name)
	if raw == "" {
		return 0, true
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		writeValidationError(ctx, name+" must be a integer")
		return 0, false
	}

	return value, true
}

func writeValidationError(ctx *gin.Context, message string) {
	ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
		Error: dto.ErrorDetail{
			Code:    "VALIDATION_ERROR",
			Message: message,
		},
	})
}
