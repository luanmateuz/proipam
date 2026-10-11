package dto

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
