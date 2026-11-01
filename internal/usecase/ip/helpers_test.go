package ip

import (
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

func newTestSubnet(id int, network string, cidr int) *entity.Subnet {
	return &entity.Subnet{
		ID:          id,
		NetworkID:   1,
		Network:     network,
		CIDR:        cidr,
		Description: "Subnet used by the IP use case tests",
		CreatedAt:   time.Now().Add(-72 * time.Hour),
		UpdatedAt:   time.Now().Add(-48 * time.Hour),
	}
}
