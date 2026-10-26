package ports

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type OrganizationRepository interface {
	// Create saves a new organization to the database
	Create(ctx context.Context, org *entity.Organization) error

	// FindByID retrieves an organization by ID
	FindByID(ctx context.Context, id int) (*entity.Organization, error)

	// FindAll retrieves all organizations
	FindAll(ctx context.Context, limit, offset int) ([]*entity.Organization, int64, error)

	// FindAllActive retrieves all active organizations
	FindAllActive(ctx context.Context, limit, offset int) ([]*entity.Organization, int64, error)

	// Update updates an existing organization in the database
	Update(ctx context.Context, org *entity.Organization) error

	// Delete removes an organization from database
	Delete(ctx context.Context, id int) error

	// Exists verify if organization exists in the database
	Exists(ctx context.Context, id int) (bool, error)

	// ExistsByCode verify if organization with given code exists in the database
	ExistsByCode(ctx context.Context, code string, excludeID int) (bool, error)

	// CountNetworkBlocks returns the number of network blocks belonging to an organization
	CountNetworkBlocks(ctx context.Context, id int) (int64, error)
}
