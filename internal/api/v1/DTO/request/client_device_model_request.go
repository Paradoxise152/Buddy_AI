package request

import common "ASP/internal/api/v1/DTO/common"

type ClientDeviceModelCreateRequest struct {
	Name            string   `json:"name" binding:"required,max=100"`
	BrandID         uint     `json:"brand_id" binding:"required"`
	Board           *string  `json:"board" binding:"omitempty,max=50"`
	DefaultAgentID  string   `json:"default_agent_id" binding:"required,max=32"`
	ClientBenefitID uint     `json:"client_benefit_id" binding:"required"`
	ImageURLs       []string `json:"image_urls"`
}

type ClientDeviceModelUpdateRequest struct {
	Name            string    `json:"name" binding:"omitempty,max=100"`
	Board           *string   `json:"board" binding:"omitempty,max=50"`
	DefaultAgentID  string    `json:"default_agent_id" binding:"omitempty,max=32"`
	ClientBenefitID uint      `json:"client_benefit_id" binding:"omitempty"`
	ImageURLs       *[]string `json:"image_urls" binding:"omitempty"`
	Status          *bool     `json:"status" binding:"omitempty"`
}

type ClientDeviceModelSearchRequest struct {
	common.PaginationRequest
	Q string `json:"q" form:"q"`
}

type ClientDeviceModelListByBrandRequest struct {
	common.PaginationRequest
}
