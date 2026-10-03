package dto

type OrganizationRequest struct {
	Name        string `json:"name" binding:"required"`
	Code        string `json:"code"`
	Description string `json:"description"`
	Contact     string `json:"contact"`
}
