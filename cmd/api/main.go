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
	"github.com/luanmateuz/proipam/internal/usecase/organization"
)

func main() {
	db, err := database.Initialize()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	log.Println("database initialized")

	// Init Repositories
	repos := repo.NewOrganizationRepository(db)
	log.Println("repositories initialized")

	// Init UseCases
	createOrganizationUC := organization.NewCreateOrganizationUseCase(repos)
	getOrganizationUC := organization.NewGetOrganizationUseCase(repos)
	listOrganizationUC := organization.NewListOrganizationUseCase(repos)
	updateOrganizationUC := organization.NewUpdateOrganizationUseCase(repos)
	deleteOrganizationUC := organization.NewDeleteOrganizationUseCase(repos)
	log.Println("usecases initialized")

	// Init Handlers
	organizationHandler := handler.NewOrganizationHandler(createOrganizationUC, getOrganizationUC, listOrganizationUC, updateOrganizationUC, deleteOrganizationUC)
	log.Println("handlers initialized")

	router := httpAdapter.NewRouter(organizationHandler)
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
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("server exited")
}
