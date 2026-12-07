package http

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/gin-contrib/requestid"
	ginslog "github.com/gin-contrib/slog"
	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/internal/adapter/http/dto"
	"github.com/luanmateuz/proipam/internal/adapter/http/handler"
)

type Router struct {
	logger *slog.Logger

	authHandler         *handler.AuthHandler
	organizationHandler *handler.OrganizationHandler
	networkHandler      *handler.NetworkHandler
	subnetHandler       *handler.SubnetHandler
	ipHandler           *handler.IPHandler
	discoveryHandler    *handler.DiscoveryHandler
	auditHandler        *handler.AuditHandler
	dashboardHandler    *handler.DashboardHandler

	// uiHandler serves the embedded interface. Nil runs API-only.
	uiHandler http.Handler
}

const apiPrefix = "/api/"

func NewRouter(logger *slog.Logger, authHandler *handler.AuthHandler, organizationHandler *handler.OrganizationHandler, networkHandler *handler.NetworkHandler, subnetHandler *handler.SubnetHandler, ipHandler *handler.IPHandler, discoveryHandler *handler.DiscoveryHandler, auditHandler *handler.AuditHandler, dashboardHandler *handler.DashboardHandler, uiHandler http.Handler) *Router {
	return &Router{
		logger:              logger.With(slog.String("component", "http")),
		authHandler:         authHandler,
		organizationHandler: organizationHandler,
		networkHandler:      networkHandler,
		subnetHandler:       subnetHandler,
		ipHandler:           ipHandler,
		discoveryHandler:    discoveryHandler,
		auditHandler:        auditHandler,
		dashboardHandler:    dashboardHandler,
		uiHandler:           uiHandler,
	}
}

const requestMessage = "http request"

func (r *Router) Setup() *gin.Engine {
	// Global router
	router := gin.New()

	router.Use(requestid.New())
	router.Use(ginslog.SetLogger(
		ginslog.WithLogger(func(ctx *gin.Context, l *slog.Logger) *slog.Logger { return r.logger }),
		ginslog.WithMessage(requestMessage),
		ginslog.WithContext(addRequestAttrs),
		ginslog.WithSkipper(r.skipRequestLog),
	))
	router.Use(gin.CustomRecoveryWithWriter(io.Discard, r.recoverPanic))

	public := router.Group("/api/v1")
	{
		public.GET("/auth/status", r.authHandler.Status)
		public.POST("/auth/login", r.authHandler.Login)
	}

	v1 := router.Group("/api/v1", r.authHandler.RequireAuth)
	{
		// Authentication routes
		auth := v1.Group("auth")
		{
			auth.GET("/admin", r.authHandler.GetAdmin)
			auth.PUT("/password", r.authHandler.ChangePassword)
			auth.POST("/api-token", r.authHandler.GenerateAPIToken)
			auth.DELETE("/api-token", r.authHandler.DisableAPIToken)
		}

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

			subnets.GET("/:id/ips", r.ipHandler.ListSubnetIPs)

			// Discovery
			subnets.POST("/:id/discovery", r.discoveryHandler.StartSubnetDiscovery)
			subnets.GET("/:id/discovery", r.discoveryHandler.GetSubnetDiscovery)
		}

		ips := v1.Group("ips")
		{
			ips.POST("", r.ipHandler.AllocateIP)
			ips.GET("", r.ipHandler.ListIPs)
			ips.GET("/:id", r.ipHandler.GetIP)
			ips.PUT("/:id", r.ipHandler.UpdateIP)
			ips.DELETE("/:id", r.ipHandler.ReleaseIP)
		}

		// Dashboard
		v1.GET("/dashboard", r.dashboardHandler.GetDashboard)

		// Audit Logs
		audit := v1.Group("audit")
		{
			audit.GET("", r.auditHandler.ListEvents)
			audit.GET("/:id", r.auditHandler.GetEvent)
		}
	}

	router.NoRoute(r.handleNoRoute)

	return router
}

// addRequestAttrs adds the request id to the request log record and, when the handler attached an error, uses it as the message.
func addRequestAttrs(ctx *gin.Context, record *slog.Record) *slog.Record {
	record.AddAttrs(slog.String("request_id", requestid.Get(ctx)))

	if err := ctx.Errors.Last(); err != nil {
		record.Message = err.Error()
	}

	return record
}

func (r *Router) skipRequestLog(ctx *gin.Context) bool {
	if !strings.HasPrefix(ctx.Request.URL.Path, apiPrefix) {
		return true
	}

	return !r.logger.Enabled(ctx.Request.Context(), statusLevel(ctx.Writer.Status()))
}

func statusLevel(status int) slog.Level {
	switch {
	case status >= http.StatusInternalServerError:
		return slog.LevelError
	case status >= http.StatusBadRequest:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}

// recoverPanic logs a panic.
func (r *Router) recoverPanic(ctx *gin.Context, recovered any) {
	r.logger.LogAttrs(ctx.Request.Context(), slog.LevelError, "panic recovered",
		slog.String("panic", fmt.Sprint(recovered)),
		slog.String("stack", string(debug.Stack())),
	)

	_ = ctx.Error(fmt.Errorf("panic: %v", recovered))

	ctx.AbortWithStatusJSON(http.StatusInternalServerError, dto.ErrorResponse{
		Error: dto.ErrorDetail{
			Code:    "INTERNAL_ERROR",
			Message: "An unexpected error occurred",
		},
	})
}

func (r *Router) handleNoRoute(ctx *gin.Context) {
	isAPIPath := strings.HasPrefix(ctx.Request.URL.Path, apiPrefix)

	if isAPIPath || r.uiHandler == nil {
		ctx.JSON(http.StatusNotFound, dto.ErrorResponse{
			Error: dto.ErrorDetail{
				Code:    "NOT_FOUND",
				Message: "route not found: " + ctx.Request.URL.Path,
			},
		})

		return
	}

	r.uiHandler.ServeHTTP(ctx.Writer, ctx.Request)
}
