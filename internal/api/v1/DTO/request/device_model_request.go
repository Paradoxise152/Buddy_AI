package request

import common "ASP/internal/api/v1/DTO/common"

type DeviceModelCreateRequest struct {
	Name            string   `json:"name" binding:"required"`
	BrandID         uint     `json:"brand_id" binding:"required"`
	Board           *string  `json:"board"`
	DefaultAgentID  string   `json:"default_agent_id" binding:"required"`
	ClientBenefitID uint     `json:"client_benefit_id" binding:"required"`
	ImageURLs       []string `json:"image_urls"`
	Duration        int      `json:"duration" binding:"gt=0" comment:"Days"`
}

type DeviceModelUpdateRequest struct {
	Name            string    `json:"name"`
	BrandID         uint      `json:"brand_id"`
	Board           *string   `json:"board"`
	DefaultAgentID  string    `json:"default_agent_id"`
	ClientBenefitID uint      `json:"client_benefit_id"`
	ImageURLs       *[]string `json:"image_urls"`
	Status          *bool     `json:"status"`
}

type DeviceModelSearchRequest struct {
	common.SearchRequest
	BrandID  uint `json:"brand_id" form:"brand_id"`
	ClientID uint `json:"client_id" form:"client_id"`
}

type DeviceModelListByBrandRequest struct {
	common.SearchRequest
	BrandID uint `json:"brand_id" form:"brand_id" binding:"required"`
}

type DeviceModelListByClientRequest struct {
	common.SearchRequest
	ClientID uint `json:"client_id" form:"client_id" binding:"required"`
}
