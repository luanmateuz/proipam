package dto

type OrganizationRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Description string `json:"description"`
	Contact     string `json:"contact"`
}

type NetworkRequest struct {
	OrganizationID int      `json:"organizationId" binding:"required"`
	Network        string   `json:"network" binding:"required"`
	CIDR           int      `json:"cidr" binding:"required,min=8,max=32"`
	Description    string   `json:"description"`
	Tags           []string `json:"tags"`
}

type UpdateNetworkRequest struct {
	Description string   `json:"description"`
	Tags        []string `json:"tags"`
}

type CreateSubnetRequest struct {
	NetworkID   int    `json:"networkId" binding:"required"` // network block id
	Name        string `json:"name" binding:"required"`
	Network     string `json:"network" binding:"required"`
	CIDR        int    `json:"cidr"`
	VlanID      *int   `json:"vlanId"`
	Description string `json:"description"`
}

type UpdateSubnetRequest struct {
	Name        string `json:"name" binding:"required"`
	VlanID      *int   `json:"vlanId"`
	Description string `json:"description"`
}

type AllocateIPRequest struct {
	SubnetID   int    `json:"subnetId" binding:"required"`
	IPAddress  string `json:"ipAddress" binding:"required"`
	MACAddress string `json:"macAddress"`
	Hostname   string `json:"hostname" binding:"required"`
	Note       string `json:"note"`
	Status     string `json:"status" binding:"required,oneof=reserved assigned"`
}

type UpdateIPRequest struct {
	IPAddress  string `json:"ipAddress" binding:"required"`
	MACAddress string `json:"macAddress"`
	Hostname   string `json:"hostname" binding:"required"`
	Note       string `json:"note"`
	Status     string `json:"status" binding:"required,oneof=reserved assigned"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type ChangePassword struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
}
