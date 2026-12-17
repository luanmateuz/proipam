package ports

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

type AdminRepository interface {
	// Get retrieves the administrator
	// Returns NotFoundError if the administrator was never created
	Get(ctx context.Context) (*entity.Admin, error)

	// Create saves the administrator on the first start
	Create(ctx context.Context, admin *entity.Admin) error

	// Save updates the password, the session version and the API version
	Save(ctx context.Context, admin *entity.Admin) error
}
