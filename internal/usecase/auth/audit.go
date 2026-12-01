package auth

import (
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

const adminResourceID = 1

type adminSnapshot struct {
	DefaultPassword   bool       `json:"defaultPassword"`
	APITokenEnabled   bool       `json:"apiTokenEnabled"`
	APITokenCreatedAt *time.Time `json:"apiTokenCreatedAt"`
}

func snapshotAdmin(admin *entity.Admin) adminSnapshot {
	return adminSnapshot{
		DefaultPassword:   admin.DefaultPassword,
		APITokenEnabled:   admin.HasAPIToken(),
		APITokenCreatedAt: admin.APITokenCreatedAt,
	}
}
