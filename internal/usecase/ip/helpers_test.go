package ip

import (
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
)

func newTestNetwork(id int) *entity.Network {
	return &entity.Network{
		ID:             id,
		OrganizationID: 1,
		Network:        "192.168.0.0",
		CIDR:           16,
		Description:    "Network Block used by the IP use case tests",
		Tags:           []string{"test"},
		CreatedAt:      time.Now().Add(-96 * time.Hour),
		UpdatedAt:      time.Now().Add(-72 * time.Hour),
	}
}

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

func newTestIP(id, subnetID int, ipAddress, hostname string) *entity.IP {
	return &entity.IP{
		ID:         id,
		SubnetID:   subnetID,
		IPAddress:  ipAddress,
		MACAddress: "aa:bb:cc:dd:ee:ff",
		Status:     entity.StatusAssigned,
		Hostname:   hostname,
		Note:       "IP allocated used by the IP use case tests	",
		CreatedAt:  time.Now().Add(-24 * time.Hour),
		UpdatedAt:  time.Now().Add(-12 * time.Hour),
	}
}
