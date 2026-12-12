package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/luanmateuz/proipam/config"
	"github.com/luanmateuz/proipam/database"
	jwt "github.com/luanmateuz/proipam/internal/adapter/auth/jwt"
	discoveryICMP "github.com/luanmateuz/proipam/internal/adapter/discovery/icmp"
	httpAdapter "github.com/luanmateuz/proipam/internal/adapter/http"
	"github.com/luanmateuz/proipam/internal/adapter/http/handler"
	repo "github.com/luanmateuz/proipam/internal/adapter/repository/gorm"
	"github.com/luanmateuz/proipam/internal/adapter/ui"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/logging"
	"github.com/luanmateuz/proipam/internal/ports"
	"github.com/luanmateuz/proipam/internal/usecase/audit"
	"github.com/luanmateuz/proipam/internal/usecase/auth"
	"github.com/luanmateuz/proipam/internal/usecase/dashboard"
	"github.com/luanmateuz/proipam/internal/usecase/discovery"
	"github.com/luanmateuz/proipam/internal/usecase/ip"
	"github.com/luanmateuz/proipam/internal/usecase/network"
	"github.com/luanmateuz/proipam/internal/usecase/organization"
	"github.com/luanmateuz/proipam/internal/usecase/subnet"
)

const shutdownGracePeriod = 5 * time.Second

func main() {
	configPath := flag.String("config", "", "path to the config file")
	resetPassword := flag.Bool("reset-password", false, "restore the administrator password to auth.password")
	flag.Parse()

	if err := run(*configPath, *resetPassword); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(configPath string, resetPassword bool) error {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	logger, closer, err := logging.New(cfg.Log)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}
	defer func() {
		_ = closer.Close()
	}()

	slog.SetDefault(logger)

	// Init Database
	db, err := database.Initialize(cfg.Database, logger)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get database connection: %w", err)
	}
	defer func() {
		_ = sqlDB.Close()
	}()
	logger.Info("database initialized")

	// Init Repositories
	organizationRepo := repo.NewOrganizationRepository(db)
	networkRepo := repo.NewNetworkRepository(db)
	subnetRepo := repo.NewSubnetRepository(db)
	ipRepo := repo.NewIPRepository(db)
	discoveryRepo := repo.NewDiscoveryRepository(db)

	logger.Info("repositories initialized")

	// Init Services
	ipCalculator := service.NewIPCalculator()
	auditRepo := repo.NewAuditRepository(db)
	auditRecorder := audit.NewRecorder(repo.NewTransactor(db), auditRepo, logger)

	adminRepo := repo.NewAdminRepository(db)
	if resetPassword {
		if err := auth.NewResetPasswordUseCase(adminRepo, logger, auditRecorder).Execute(context.Background(), cfg.Auth.Password); err != nil {
			return fmt.Errorf("failed to reset the administrator password: %w", err)
		}

		return nil
	}

	// Init UseCases
	createOrganizationUC := organization.NewCreateOrganizationUseCase(organizationRepo, auditRecorder)
	getOrganizationUC := organization.NewGetOrganizationUseCase(organizationRepo)
	listOrganizationUC := organization.NewListOrganizationUseCase(organizationRepo)
	updateOrganizationUC := organization.NewUpdateOrganizationUseCase(organizationRepo, auditRecorder)
	deleteOrganizationUC := organization.NewDeleteOrganizationUseCase(organizationRepo, auditRecorder)

	createNetworkUC := network.NewCreateNetworkUseCase(networkRepo, organizationRepo, auditRecorder)
	getNetworkUC := network.NewGetNetworkUseCase(networkRepo, ipRepo, ipCalculator)
	listNetworkUC := network.NewListNetworkUseCase(networkRepo, subnetRepo, ipRepo, ipCalculator)
	deleteNetworkUC := network.NewDeleteNetworkUseCase(networkRepo, auditRecorder)
	updateNetworkUC := network.NewUpdateNetworkUseCase(networkRepo, auditRecorder)

	createSubnetUC := subnet.NewCreateSubnetUseCase(networkRepo, subnetRepo, auditRecorder)
	getSubnetUC := subnet.NewGetSubnetUseCase(subnetRepo, networkRepo, ipRepo, ipCalculator)
	listSubnetUC := subnet.NewListSubnetUseCase(subnetRepo, ipRepo, ipCalculator)
	deleteSubnetUC := subnet.NewDeleteSubnetUseCase(subnetRepo, discoveryRepo, auditRecorder)
	updateSubnetUC := subnet.NewUpdateSubnetUseCase(subnetRepo, auditRecorder)

	allocateIPUC := ip.NewAllocateIPUseCase(ipRepo, subnetRepo, ipCalculator, auditRecorder)
	releaseIPUC := ip.NewReleaseIPUseCase(ipRepo, auditRecorder)
	listIPUC := ip.NewListIPUseCase(ipRepo, subnetRepo)
	getIPUC := ip.NewGetIPUseCase(ipRepo, subnetRepo, networkRepo)
	updateIPUC := ip.NewUpdateIPUseCase(ipRepo, subnetRepo, ipCalculator, auditRecorder)
	listSubnetIPsUC := ip.NewListSubnetIPsUseCase(ipRepo, subnetRepo, discoveryRepo, ipCalculator)

	logger.Info("use cases initialized")

	// Init Discovery
	discoverer := discoveryICMP.New(discoveryICMP.Options{
		Timeout:   cfg.Discovery.Timeout,
		BatchSize: cfg.Discovery.BatchSize,
		PreferRaw: cfg.Discovery.Privileged,
	})

	discoveryEnabled := cfg.Discovery.Enabled

	if discoveryEnabled {
		mode, err := discoverer.Check()
		if err != nil {
			logger.Warn("discovery unavailable, disabling feature", slog.String("error", err.Error()))
			discoveryEnabled = false
		} else {
			logger.Info("discovery enabled", slog.String("mode", string(mode)))
		}
	}

	discoveryRegistry := discovery.NewRegistry()
	startDiscoveryUC := discovery.NewStartSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, discoverer, ipCalculator, discoveryRegistry, discovery.Options{
		Enabled:          discoveryEnabled,
		BatchSize:        cfg.Discovery.BatchSize,
		MaxAddresses:     cfg.Discovery.MaxAddresses,
		DiscoveryTimeout: cfg.Discovery.Timeout,
	}, logger, auditRecorder)
	getDiscoveryUC := discovery.NewGetSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, discoveryRegistry, discoveryEnabled)

	// Init Handlers
	authHandler, err := newAuthHandler(context.Background(), cfg.Auth, adminRepo, auditRecorder, logger)
	if err != nil {
		return err
	}

	organizationHandler := handler.NewOrganizationHandler(createOrganizationUC, getOrganizationUC, listOrganizationUC, updateOrganizationUC, deleteOrganizationUC)
	networkHandler := handler.NewNetworkHandler(createNetworkUC, getNetworkUC, listNetworkUC, deleteNetworkUC, updateNetworkUC)
	subnetHandler := handler.NewSubnetHandler(createSubnetUC, getSubnetUC, listSubnetUC, deleteSubnetUC, updateSubnetUC)
	ipHandler := handler.NewIPHandler(allocateIPUC, releaseIPUC, listIPUC, getIPUC, updateIPUC, listSubnetIPsUC)
	discoveryHandler := handler.NewDiscoveryHandler(startDiscoveryUC, getDiscoveryUC)
	auditHandler := handler.NewAuditHandler(audit.NewListEventsUseCase(auditRepo), audit.NewGetEventUseCase(auditRepo))
	dashboardHandler := handler.NewDashboardHandler(dashboard.NewGetDashboardUseCase(organizationRepo, networkRepo, subnetRepo, ipRepo, discoveryRepo, auditRepo, ipCalculator, cfg.Discovery.Enabled))

	logger.Info("handlers initialized")

	// Init Web UI
	uiHandler, err := ui.Handler()
	if err != nil {
		logger.Info("web interface not embedded, running API-only", slog.String("error", err.Error()))
		uiHandler = nil
	}

	gin.SetMode(gin.ReleaseMode)

	// Init Router
	router := httpAdapter.NewRouter(logger, authHandler, organizationHandler, networkHandler, subnetHandler, ipHandler, discoveryHandler, auditHandler, dashboardHandler, uiHandler)

	ginEngine := router.Setup()

	// Init HTTP Server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: ginEngine,
	}

	logger.Info("application initialized")

	return runServer(srv, logger, cfg.Server.Port, uiHandler != nil)
}

func newAuthHandler(ctx context.Context, cfg config.Auth, adminRepo ports.AdminRepository, recorder *audit.Recorder, logger *slog.Logger) (*handler.AuthHandler, error) {
	if !cfg.Enabled {
		logger.Warn("authentication is disabled")
		return handler.NewAdminHandler(false, nil, nil, nil, nil, nil, nil), nil
	}

	admin, err := auth.NewBoostrapUseCase(adminRepo, logger).Execute(ctx, cfg.Password)
	if err != nil {
		return nil, err
	}

	tokens, err := jwt.New(admin.SigningKey)
	if err != nil {
		return nil, err
	}

	logger.Warn("authentication is enabled")
	return handler.NewAdminHandler(true,
		auth.NewAuthenticateUseCase(adminRepo, tokens, cfg.Username),
		auth.NewLoginUseCase(adminRepo, tokens, cfg.Username, cfg.SessionTTL),
		auth.NewGetAdminUseCase(adminRepo, cfg.Username),
		auth.NewChangePasswordUseCase(adminRepo, tokens, cfg.Username, cfg.SessionTTL, logger, recorder),
		auth.NewGenerateAPITokenUseCase(adminRepo, tokens, cfg.Username, logger, recorder),
		auth.NewDisabledAPITokenUseCase(adminRepo, logger, recorder),
	), nil
}

func runServer(srv *http.Server, logger *slog.Logger, port int, uiEnabled bool) error {
	srvErr := make(chan error, 1)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting HTTP server", slog.Int("port", port))

		if err := srv.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			srvErr <- err
		}
	}()

	logger.Info("API available", slog.String("url", fmt.Sprintf("http://localhost:%d/api/v1", port)))

	if uiEnabled {
		logger.Info("web interface available", slog.String("url", fmt.Sprintf("http://localhost:%d/", port)))
	}

	select {
	case err := <-srvErr:
		if shutdownErr := shutdown(srv); shutdownErr != nil {
			return errors.Join(
				fmt.Errorf("HTTP server failed: %w", err),
				fmt.Errorf("failed to shutdown HTTP server: %w", shutdownErr),
			)
		}

		return fmt.Errorf("HTTP server failed: %w", err)

	case <-ctx.Done():
		logger.Info("shutting down HTTP server")
	}

	if err := shutdown(srv); err != nil {
		return fmt.Errorf("failed to shutdown HTTP server: %w", err)
	}

	logger.Info("HTTP server stopped")

	return nil
}

func shutdown(srv *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		if closeErr := srv.Close(); closeErr != nil {
			return errors.Join(err, closeErr)
		}

		return err
	}

	return nil
}
