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
