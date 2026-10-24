package dto

import (
	"github.com/luanmateuz/proipam/internal/domain/entity"
	networkUC "github.com/luanmateuz/proipam/internal/usecase/network"
)

type OrganizationResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Contact     string `json:"contact"`
	Active      bool   `json:"active"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type NetworkResponse struct {
	ID               int      `json:"id"`
	OrganizationID   int      `json:"organizationId"`
	Network          string   `json:"network"`
	CIDR             int      `json:"cidr"`
	CIDRNotation     string   `json:"cidrNotation"`
	BroadcastAddress string   `json:"broadcastAddress"`
	Description      string   `json:"description"`
	Tags             []string `json:"tags"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
}

type NetworkSummaryResponse struct {
	Network       NetworkResponse `json:"network"`
	TotalIPs      uint32          `json:"totalIPs"`
	UsableIPs     uint32          `json:"usableIPs"`
	AllocatedIPPs uint32          `json:"allocatedIPs"`
	AvailableIPs  uint32          `json:"availableIPs"`
	SubnetCount   uint32          `json:"subnetCount"`
	Utilization   float64         `json:"utilization"`
}

// MapNetworkToResponse maps an organization entity to response DTO
func MapNetworkToResponse(network *entity.Network) NetworkResponse {
	return NetworkResponse{
		ID:               network.ID,
		OrganizationID:   network.OrganizationID,
		Network:          network.Network,
		BroadcastAddress: network.GetBroadcastAddress(), // TODO: move to statics block (impl. temporary)
		CIDR:             network.CIDR,
		CIDRNotation:     network.GetCIDRNotation(),
		Description:      network.Description,
		Tags:             network.Tags,
		CreatedAt:        network.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        network.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func MapNetworkSummaryToResponse(summary *networkUC.NetworkSummary) NetworkSummaryResponse {
	return NetworkSummaryResponse{
		Network:       MapNetworkToResponse(summary.Network),
		TotalIPs:      summary.TotalIPs,
		UsableIPs:     summary.UsableIPs,
		AllocatedIPPs: summary.AllocatedIPs,
		AvailableIPs:  summary.AvailableIPs,
		SubnetCount:   summary.SubnetCount,
		Utilization:   summary.Utilization,
	}
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type SubnetResponse struct {
	ID           int    `json:"id"`
	NetworkID    int    `json:"networkId"`
	Name         string `json:"name"`
	Network      string `json:"network"`
	CIDR         int    `json:"cidr"`
	CIDRNotation string `json:"cidrNotation"`
	Description  string `json:"description"`
	VlanID       *int   `json:"vlanId"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
}

type AllocateIPResponse struct {
	ID         int    `json:"id"`
	SubnetID   int    `json:"subnetId"`
	IPAddress  string `json:"ipAddress"`
	MACAddress string `json:"macAddress"`
	Status     string `json:"status"`
	Hostname   string `json:"hostname"`
	Note       string `json:"note"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}

type AllocationSummaryResponse struct {
	Allocation AllocateIPResponse `json:"allocation"`
	Subnet     SubnetResponse     `json:"subnet"`
}
