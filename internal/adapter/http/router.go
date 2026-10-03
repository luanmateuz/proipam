package http

import (
	"github.com/gin-gonic/gin"
	"github.com/luanmateuz/proipam/internal/adapter/http/handler"
)

type Router struct {
	organizationHandler *handler.OrganizationHandler
}

func NewRouter(organizationHandler *handler.OrganizationHandler) *Router {
	return &Router{
		organizationHandler: organizationHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	// Global router
	router := gin.New()

	router.Use(gin.Recovery())

	v1 := router.Group("/api/v1")
	{
		organizations := v1.Group("organizations")
		{
			organizations.POST("", r.organizationHandler.CreateOrganization)
		}
	}

	return router
}
