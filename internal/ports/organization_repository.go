package ports

import (
	"context"

	"github.com/luanmateuz/proipam/internal/domain"
)

type OrganizationRepository interface {
	Create(ctx context.Context, org *domain.Organization) error
}
