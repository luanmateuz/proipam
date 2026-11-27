package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/luanmateuz/proipam/config"
	"github.com/luanmateuz/proipam/database"
	discoveryICMP "github.com/luanmateuz/proipam/internal/adapter/discovery/icmp"
	httpAdapter "github.com/luanmateuz/proipam/internal/adapter/http"
	"github.com/luanmateuz/proipam/internal/adapter/http/handler"
	repo "github.com/luanmateuz/proipam/internal/adapter/repository/gorm"
	"github.com/luanmateuz/proipam/internal/adapter/ui"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/usecase/discovery"
	"github.com/luanmateuz/proipam/internal/usecase/ip"
	"github.com/luanmateuz/proipam/internal/usecase/network"
	"github.com/luanmateuz/proipam/internal/usecase/organization"
	"github.com/luanmateuz/proipam/internal/usecase/subnet"
)

const shutdownGracePeriod = 5 * time.Second

func main() {
	configPath := flag.String("config", "", "path to the config file")
	flag.Parse()

	config, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.Initialize(config.Database, nil)
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	log.Println("database initialized")

	// Init Repositories
	organiztionRepo := repo.NewOrganizationRepository(db)
	networkRepo := repo.NewNetworkRepository(db)
	subnetRepo := repo.NewSubnetRepository(db)
	ipRepo := repo.NewIPRepository(db)
	discoveryRepo := repo.NewDiscoveryRepository(db)
	log.Println("repositories initialized")

	// Init Services
	ipCalculator := service.NewIPCalculator()

	// Init UseCases
	createOrganizationUC := organization.NewCreateOrganizationUseCase(organiztionRepo)
	getOrganizationUC := organization.NewGetOrganizationUseCase(organiztionRepo)
	listOrganizationUC := organization.NewListOrganizationUseCase(organiztionRepo)
	updateOrganizationUC := organization.NewUpdateOrganizationUseCase(organiztionRepo)
	deleteOrganizationUC := organization.NewDeleteOrganizationUseCase(organiztionRepo)

	createNetworkUC := network.NewCreateNetworkUseCase(networkRepo, organiztionRepo)
	getNetworkUC := network.NewGetNetworkUseCase(networkRepo, ipRepo, ipCalculator)
	listNetworkUC := network.NewListNetworkUseCase(networkRepo, subnetRepo, ipRepo, ipCalculator)
	deleteNetworkUC := network.NewDeleteNetworkUseCase(networkRepo)
	updateNetworkUC := network.NewUpdateNetworkUseCase(networkRepo)

	createSubnetUC := subnet.NewCreateSubnetUseCase(networkRepo, subnetRepo)
	getSubnetUC := subnet.NewGetSubnetUseCase(subnetRepo, networkRepo, ipRepo, ipCalculator)
	listSubnetUC := subnet.NewListSubnetUseCase(subnetRepo, ipRepo, ipCalculator)
	deleteSubnetUC := subnet.NewDeleteSubnetUseCase(subnetRepo)
	updateSubnetUC := subnet.NewUpdateSubnetUseCase(subnetRepo)

	allocateIPUC := ip.NewAllocateIPUseCase(ipRepo, subnetRepo, ipCalculator)
	releaseIPUC := ip.NewReleaseIPUseCase(ipRepo)
	listIPUC := ip.NewListIPUseCase(ipRepo, subnetRepo)
	getIPUC := ip.NewGetIPUseCase(ipRepo, subnetRepo, networkRepo)
	updateIPUC := ip.NewUpdateIPUseCase(ipRepo, subnetRepo, ipCalculator)
	listSubnetIPsUC := ip.NewListSubnetIPsUseCase(ipRepo, subnetRepo, discoveryRepo, ipCalculator)

	log.Println("usecases initialized")

	discoverer := discoveryICMP.New(discoveryICMP.Options{
		Timeout:   config.Discovery.Timeout,
		BatchSize: config.Discovery.BatchSize,
		PreferRaw: config.Discovery.Privileged,
	})

	if config.Discovery.Enabled {
		if mode, err := discoverer.Check(); err != nil {
			log.Printf("discovery is enabled but no socket is available: %v", err)
		} else {
			log.Printf("discovery enabled, discovering in %s mode", mode)
		}
	}

	discoveryRegistry := discovery.NewRegistry()
	startDiscoveryUC := discovery.NewStartSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, discoverer, ipCalculator, discoveryRegistry, discovery.Options{
		Enabled:          config.Discovery.Enabled,
		BatchSize:        config.Discovery.BatchSize,
		MaxAddresses:     config.Discovery.MaxAddresses,
		DiscoveryTimeout: config.Discovery.Timeout,
	})
	getDiscoveryUC := discovery.NewGetSubnetDiscoveryUseCase(subnetRepo, discoveryRepo, discoveryRegistry, config.Discovery.Enabled)

	// Init Handlers
	organizationHandler := handler.NewOrganizationHandler(createOrganizationUC, getOrganizationUC, listOrganizationUC, updateOrganizationUC, deleteOrganizationUC)
	networkHandler := handler.NewNetworkHandler(createNetworkUC, getNetworkUC, listNetworkUC, deleteNetworkUC, updateNetworkUC)
	subnetHandler := handler.NewSubnetHandler(createSubnetUC, getSubnetUC, listSubnetUC, deleteSubnetUC, updateSubnetUC)
	ipHandler := handler.NewIPHandler(allocateIPUC, releaseIPUC, listIPUC, getIPUC, updateIPUC, listSubnetIPsUC)
	discoveryHandler := handler.NewDiscoveryHandler(startDiscoveryUC, getDiscoveryUC)

	log.Println("handlers initialized")

	// web ui
	uiHandler, err := ui.Handler()
	if err != nil {
		log.Printf("web interface not embedded, running API-only: %v", err)
		uiHandler = nil
	}

	router := httpAdapter.NewRouter(organizationHandler, networkHandler, subnetHandler, ipHandler, discoveryHandler, uiHandler)
	ginEngine := router.Setup()

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", config.Server.Port),
		Handler: ginEngine,
	}

	go func() {
		log.Printf("server running on :%d", config.Server.Port)
		log.Printf("api available on http://localhost:%d/api/v1", config.Server.Port)

		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	if err := shutdown(srv); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server exited")
}

func shutdown(srv *http.Server) error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
	defer cancel()

	return srv.Shutdown(ctx)
}
