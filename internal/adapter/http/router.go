package http

import (
	"github.com/gin-gonic/gin"
	"github.com/luanmateuz/proipam/internal/adapter/http/handler"
)

type Router struct {
	organizationHandler *handler.OrganizationHandler
	networkHandler      *handler.NetworkHandler
	subnetHandler       *handler.SubnetHandler
}

func NewRouter(organizationHandler *handler.OrganizationHandler, networkHandler *handler.NetworkHandler, subnetHandler *handler.SubnetHandler) *Router {
	return &Router{
		organizationHandler: organizationHandler,
		networkHandler:      networkHandler,
		subnetHandler:       subnetHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	// Global router
	router := gin.New()

	router.Use(gin.Recovery())

	v1 := router.Group("/api/v1")
	{
		// Organizations routes
		organizations := v1.Group("organizations")
		{
			organizations.POST("", r.organizationHandler.CreateOrganization)
			organizations.GET("", r.organizationHandler.ListOrganizations)
			organizations.GET("/:id", r.organizationHandler.GetOrganization)
			organizations.PUT("/:id", r.organizationHandler.UpdateOrganization)
			organizations.DELETE("/:id", r.organizationHandler.DeleteOrganization)
		}

		// Networks routes
		networks := v1.Group("networks")
		{
			networks.POST("", r.networkHandler.CreateNetwork)
			networks.GET("", r.networkHandler.ListNetworks)
			networks.GET("/:id", r.networkHandler.GetNetwork)
			networks.DELETE("/:id", r.networkHandler.DeleteNetwork)
			networks.PUT("/:id", r.networkHandler.UpdateNetwork)
		}

		// Subnets routes
		subnets := v1.Group("subnets")
		{
			subnets.POST("", r.subnetHandler.CreateSubnet)
			subnets.GET("", r.subnetHandler.ListSubnets)
			subnets.GET("/:id", r.subnetHandler.GetSubnet)
			subnets.DELETE("/:id", r.subnetHandler.DeleteSubnet)
			subnets.PUT("/:id", r.subnetHandler.UpdateSubnet)
		}
	}

	return router
}
