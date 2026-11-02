package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/luanmateuz/proipam/database"
	httpAdapter "github.com/luanmateuz/proipam/internal/adapter/http"
	"github.com/luanmateuz/proipam/internal/adapter/http/handler"
	repo "github.com/luanmateuz/proipam/internal/adapter/repository/gorm"
	"github.com/luanmateuz/proipam/internal/domain/service"
	"github.com/luanmateuz/proipam/internal/usecase/ip"
	"github.com/luanmateuz/proipam/internal/usecase/network"
	"github.com/luanmateuz/proipam/internal/usecase/organization"
	"github.com/luanmateuz/proipam/internal/usecase/subnet"
)

func main() {
	db, err := database.Initialize()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	log.Println("database initialized")

	// Init Repositories
	organiztionRepo := repo.NewOrganizationRepository(db)
	networkRepo := repo.NewNetworkRepository(db)
	subnetRepo := repo.NewSubnetRepository(db)
	ipRepo := repo.NewIPRepository(db)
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
	getSubnetUC := subnet.NewGetSubnetUseCase(subnetRepo, networkRepo, ipCalculator)
	listSubnetUC := subnet.NewListSubnetUseCase(subnetRepo, ipCalculator)
	deleteSubnetUC := subnet.NewDeleteSubnetUseCase(subnetRepo)
	updateSubnetUC := subnet.NewUpdateSubnetUseCase(subnetRepo)

	allocateIPUC := ip.NewAllocateIPUseCase(ipRepo, subnetRepo, ipCalculator)
	releaseIPUC := ip.NewReleaseIPUseCase(ipRepo)
	listIPUC := ip.NewListIPUseCase(ipRepo, subnetRepo)
	getIPUC := ip.NewGetIPUseCase(ipRepo, subnetRepo, networkRepo)
	updateIPUC := ip.NewUpdateIPUseCase(ipRepo, subnetRepo, ipCalculator)
	listSubnetIPsUC := ip.NewListSubnetIPsUseCase(ipRepo, subnetRepo, ipCalculator)

	log.Println("usecases initialized")

	// Init Handlers
	organizationHandler := handler.NewOrganizationHandler(createOrganizationUC, getOrganizationUC, listOrganizationUC, updateOrganizationUC, deleteOrganizationUC)
	networkHandler := handler.NewNetworkHandler(createNetworkUC, getNetworkUC, listNetworkUC, deleteNetworkUC, updateNetworkUC)
	subnetHandler := handler.NewSubnetHandler(createSubnetUC, getSubnetUC, listSubnetUC, deleteSubnetUC, updateSubnetUC)
	ipHandler := handler.NewIPHandler(allocateIPUC, releaseIPUC, listIPUC, getIPUC, updateIPUC, listSubnetIPsUC)
	log.Println("handlers initialized")

	router := httpAdapter.NewRouter(organizationHandler, networkHandler, subnetHandler, ipHandler)
	ginEngine := router.Setup()

	srv := &http.Server{
		Addr:    ":8080",
		Handler: ginEngine,
	}

	go func() {
		log.Println("server running on :8080")
		log.Println("api available on http://localhost:8080/api/v1")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
		cancel()
	}

	log.Println("server exited")
}
