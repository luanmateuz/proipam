package dto

import (
	"encoding/json"
	"time"

	"github.com/luanmateuz/proipam/internal/domain/entity"
	"github.com/luanmateuz/proipam/internal/domain/service"
	auditUC "github.com/luanmateuz/proipam/internal/usecase/audit"
	authUC "github.com/luanmateuz/proipam/internal/usecase/auth"
	discoveryUC "github.com/luanmateuz/proipam/internal/usecase/discovery"
	ipUC "github.com/luanmateuz/proipam/internal/usecase/ip"
	networkUC "github.com/luanmateuz/proipam/internal/usecase/network"
	subnetUC "github.com/luanmateuz/proipam/internal/usecase/subnet"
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

// MapNetworkToResponse maps an organization entity to response DTO.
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

type SubnetSummaryResponse struct {
	Subnet       SubnetResponse `json:"subnet"`
	TotalIPs     uint32         `json:"totalIPs"`
	UsableIPs    uint32         `json:"usableIPs"`
	AllocatedIPs uint32         `json:"allocatedIPs"`
	AvailableIPs uint32         `json:"availableIPs"`
	Utilization  float64        `json:"utilization"`
}

type SubnetStatisticsResponse struct {
	TotalIPs         uint32  `json:"totalIPs"`
	UsableIPs        uint32  `json:"usableIPs"`
	AllocatedIPPs    uint32  `json:"allocatedIPs"`
	AvailableIPs     uint32  `json:"availableIPs"`
	ReservedIPs      uint32  `json:"reservedIPs"`
	AssignedIPs      uint32  `json:"assignedIPs"`
	Utilization      float64 `json:"utilization"`
	NetworkAddress   string  `json:"networkAddress"`
	BroadcastAddress string  `json:"broadcastAddress"`
	FirstUsableIP    string  `json:"firstUsableIP"`
	LastUsableIP     string  `json:"lastUsableIP"`
}

type SubnetDetailResponse struct {
	Subnet     SubnetResponse           `json:"subnet"`
	Network    NetworkResponse          `json:"network"`
	Statistics SubnetStatisticsResponse `json:"statistics"`
}

func MapSubnetToResponse(subnet *entity.Subnet) SubnetResponse {
	return SubnetResponse{
		ID:           subnet.ID,
		NetworkID:    subnet.NetworkID,
		Name:         subnet.Name,
		Network:      subnet.Network,
		CIDR:         subnet.CIDR,
		CIDRNotation: subnet.GetCIDRNotation(),
		Description:  subnet.Description,
		VlanID:       subnet.VlanID,
		CreatedAt:    subnet.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:    subnet.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func MapSubnetSummaryToResponse(summary *subnetUC.SubnetSummary) SubnetSummaryResponse {
	return SubnetSummaryResponse{
		Subnet:       MapSubnetToResponse(summary.Subnet),
		TotalIPs:     summary.TotalIPs,
		UsableIPs:    summary.UsableIPs,
		AllocatedIPs: summary.AllocatedIPs,
		AvailableIPs: summary.AvailableIPs,
		Utilization:  summary.Utilization,
	}
}

func MapSubnetStatisticsResponse(stats *service.SubnetStatistics) SubnetStatisticsResponse {
	return SubnetStatisticsResponse{
		TotalIPs:         stats.TotalIPs,
		UsableIPs:        stats.UsableIPs,
		AllocatedIPPs:    stats.AllocatedIPs,
		AvailableIPs:     stats.AvailableIPs,
		ReservedIPs:      stats.ReservedIPs,
		AssignedIPs:      stats.AssignedIPs,
		Utilization:      stats.Utilization,
		NetworkAddress:   stats.NetworkAddress,
		BroadcastAddress: stats.BroadcastAddress,
		FirstUsableIP:    stats.FirstUsableIP,
		LastUsableIP:     stats.LastUsableIP,
	}
}

func MapSubnetDetailResponse(output *subnetUC.GetSubnetOutput) SubnetDetailResponse {
	return SubnetDetailResponse{
		Subnet:     MapSubnetToResponse(output.Subnet),
		Network:    MapNetworkToResponse(output.Network),
		Statistics: MapSubnetStatisticsResponse(output.Statistics),
	}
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

type AllocationIPDetailResponse struct {
	Allocation AllocateIPResponse `json:"allocation"`
	Subnet     SubnetResponse     `json:"subnet"`
	Network    NetworkResponse    `json:"network"`
}

func MapIPToResponse(ip *entity.IP) AllocateIPResponse {
	return AllocateIPResponse{
		ID:         ip.ID,
		SubnetID:   ip.SubnetID,
		IPAddress:  ip.IPAddress,
		MACAddress: ip.MACAddress,
		Status:     string(ip.Status),
		Hostname:   ip.Hostname,
		Note:       ip.Note,
		CreatedAt:  ip.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  ip.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func ToAllocationSummaryResponse(ip *ipUC.AllocationSummary) AllocationSummaryResponse {
	return AllocationSummaryResponse{
		Allocation: MapIPToResponse(ip.Allocation),
		Subnet:     MapSubnetToResponse(ip.Subnet),
	}
}

func ToAllocationIPDetailResponse(output *ipUC.GetIPOutput) AllocationIPDetailResponse {
	return AllocationIPDetailResponse{
		Allocation: MapIPToResponse(output.IP),
		Subnet:     MapSubnetToResponse(output.Subnet),
		Network:    MapNetworkToResponse(output.Network),
	}
}

// AddressDiscoveryResponse is the last network evidence for an ip address.
type AddressDiscoveryResponse struct {
	Responded    bool    `json:"responded"`
	RTTMs        float64 `json:"rttMs"`
	DiscoveredAt string  `json:"discoveredAt"`
}

// SubnetIPAddressResponse is one ip address of a subnet space.
type SubnetIPAddressResponse struct {
	IPAddress  string                    `json:"ipAddress"`
	Status     string                    `json:"status"`
	Allocation *AllocateIPResponse       `json:"allocation"`
	Discovery  *AddressDiscoveryResponse `json:"discovery"`
	Unmanaged  bool                      `json:"unmanaged"`
}

type SubnetIPAddressesResponse struct {
	Subnet    SubnetResponse            `json:"subnet"`
	Addresses []SubnetIPAddressResponse `json:"addresses"`
	Total     int                       `json:"total"`
	Page      int                       `json:"page"`
	Limit     int                       `json:"limit"`
}

func MapSubnetIPAddressesToResponse(output *ipUC.ListSubnetIPsOutput) SubnetIPAddressesResponse {
	addresses := make([]SubnetIPAddressResponse, 0, len(output.IPAddresses))

	for _, ipAddress := range output.IPAddresses {
		entry := SubnetIPAddressResponse{
			IPAddress: ipAddress.IPAddress,
			Status:    string(ipAddress.Status),
		}

		if ipAddress.Allocation != nil {
			allocation := MapIPToResponse(ipAddress.Allocation)
			entry.Allocation = &allocation
		}

		if ipAddress.Discovery != nil {
			entry.Discovery = &AddressDiscoveryResponse{
				Responded:    ipAddress.Discovery.Responded,
				RTTMs:        float64(ipAddress.Discovery.RTT.Microseconds()) / 1000,
				DiscoveredAt: ipAddress.Discovery.DiscoveredAt.Format("2006-01-02T15:04:05Z07:00"),
			}
		}

		entry.Unmanaged = ipAddress.Unmanaged()

		addresses = append(addresses, entry)
	}

	return SubnetIPAddressesResponse{
		Subnet:    MapSubnetToResponse(output.Subnet),
		Addresses: addresses,
		Total:     output.Total,
		Page:      output.Page,
		Limit:     output.Limit,
	}
}

type DiscoveryScanResponse struct {
	Status          string  `json:"status"`
	TotalAddresses  int     `json:"totalAddresses"`
	DiscoveredCount int     `json:"discoveredCount"`
	RespondedCount  int     `json:"respondedCount"`
	StartedAt       string  `json:"startedAt"`
	FinishedAt      *string `json:"finishedAt"`
	Error           string  `json:"error,omitempty"`
}

type SubnetDiscoveryResponse struct {
	Subnet           SubnetResponse         `json:"subnet"`
	Enabled          bool                   `json:"enabled"`
	Scan             *DiscoveryScanResponse `json:"scan"`
	DiscoveredCount  int                    `json:"discoveredCount"`
	RespondedCount   int                    `json:"respondedCount"`
	LastDiscoveredAt *string                `json:"lastDiscoveredAt"`
}

func MapDiscoveryScanToResponse(scan *discoveryUC.Scan) *DiscoveryScanResponse {
	if scan == nil {
		return nil
	}

	response := &DiscoveryScanResponse{
		Status:          string(scan.Status),
		TotalAddresses:  scan.TotalAddresses,
		DiscoveredCount: scan.DiscoveredCount,
		RespondedCount:  scan.RespondedCount,
		StartedAt:       scan.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
		Error:           scan.Error,
	}

	if scan.FinishedAt != nil {
		finishedAt := scan.FinishedAt.Format("2006-01-02T15:04:05Z07:00")
		response.FinishedAt = &finishedAt
	}

	return response
}

func MapSubnetDiscoveryToResponse(output *discoveryUC.GetSubnetDiscoveryOutput) SubnetDiscoveryResponse {
	response := SubnetDiscoveryResponse{
		Subnet:          MapSubnetToResponse(output.Subnet),
		Enabled:         output.Enabled,
		Scan:            MapDiscoveryScanToResponse(output.Scan),
		DiscoveredCount: output.DiscoveredCount,
		RespondedCount:  output.RespondedCount,
	}

	if output.LastDiscoveredAt != nil {
		lastDiscoveredAt := output.LastDiscoveredAt.Format("2006-01-02T15:04:05Z07:00")
		response.LastDiscoveredAt = &lastDiscoveredAt
	}

	return response
}

func MapStartDiscoveryToResponse(output *discoveryUC.StartSubnetDiscoveryOutput) SubnetDiscoveryResponse {
	return SubnetDiscoveryResponse{
		Subnet:  MapSubnetToResponse(output.Subnet),
		Enabled: true,
		Scan:    MapDiscoveryScanToResponse(output.Scan),
	}
}

type AuthStatusResponse struct {
	Enabled bool `json:"enabled"`
}

// SessionResponse is a session token, returned by the login and the password change.
type SessionResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expiresAt"`
}

// APITokenResponse is returned once, when the API Token is generated.
type APITokenResponse struct {
	Token     string `json:"token"`
	CreatedAt string `json:"createdAt"`
}

// APITokenInfoResponse describe the active API Token, without the token itself.
type APITokenInfoResponse struct {
	CreatedAt string `json:"createdAt"`
}

type AdminResponse struct {
	Username        string                `json:"username"`
	DefaultPassword bool                  `json:"defaultPassword"`
	APIToken        *APITokenInfoResponse `json:"apiToken"`
}

func MapSessionToResponse(output *authUC.SessionOutput) SessionResponse {
	return SessionResponse{
		Token:     output.Token,
		ExpiresAt: output.ExpiresAt.Format(time.RFC3339),
	}
}

func MapAdminToResponse(output *authUC.GetAdminOutput) AdminResponse {
	response := AdminResponse{
		Username:        output.Username,
		DefaultPassword: output.DefaultPassword,
	}

	if output.APITokenCreatedAt != nil {
		response.APIToken = &APITokenInfoResponse{CreatedAt: output.APITokenCreatedAt.Format(time.RFC3339)}
	}

	return response
}

// AuditEventResponse is an audit event in the list, without the snapshots.
type AuditEventResponse struct {
	ID           int    `json:"id"`
	OccurredAt   string `json:"occurredAt"`
	Actor        string `json:"actor"`
	Credential   string `json:"credential"`
	Action       string `json:"action"`
	ResourceType string `json:"resourceType"`
	ResourceID   int    `json:"resourceId"`
}

// AuditEventDetailResponse is an audit event with its snapshots. A snapshot that does not
// apply, such as the "before" of a creation, is null.
type AuditEventDetailResponse struct {
	AuditEventResponse

	Before json.RawMessage `json:"before"`
	After  json.RawMessage `json:"after"`
}

type AuditEventListResponse struct {
	Events []AuditEventResponse `json:"events"`
	Total  int                  `json:"total"`
	Page   int                  `json:"page"`
	Limit  int                  `json:"limit"`
}

func MapAuditEventToResponse(event *entity.AuditEvent) AuditEventResponse {
	return AuditEventResponse{
		ID:           event.ID,
		OccurredAt:   event.OccurredAt.UTC().Format(time.RFC3339Nano),
		Actor:        event.Actor,
		Credential:   string(event.Credential),
		Action:       string(event.Action),
		ResourceType: string(event.ResourceType),
		ResourceID:   event.ResourceID,
	}
}

func MapAuditEventToDetailResponse(event *entity.AuditEvent) AuditEventDetailResponse {
	return AuditEventDetailResponse{
		AuditEventResponse: MapAuditEventToResponse(event),
		Before:             nullableSnapshot(event.Before),
		After:              nullableSnapshot(event.After),
	}
}

func MapAuditEventsToListResponse(output *auditUC.ListEventsOutput) AuditEventListResponse {
	events := make([]AuditEventResponse, 0, len(output.Events))
	for _, event := range output.Events {
		events = append(events, MapAuditEventToResponse(event))
	}

	return AuditEventListResponse{
		Events: events,
		Total:  output.Total,
		Page:   output.Page,
		Limit:  output.Limit,
	}
}

// nullableSnapshot turns a missing snapshot into JSON null. An empty RawMessage would
// make the encoder fail.
func nullableSnapshot(snapshot json.RawMessage) json.RawMessage {
	if len(snapshot) == 0 {
		return json.RawMessage("null")
	}

	return snapshot
}
