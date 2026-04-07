package request

import common "ASP/internal/api/v1/DTO/common"

type ClientBrandCreateRequest struct {
	BrandName        string `json:"brand_name" binding:"required"`
	BrandDescription string `json:"brand_description" binding:"required"`
	IconURL          string `json:"icon_url"`
}

type ClientBrandUpdateRequest struct {
	BrandName        string `json:"brand_name"`
	BrandDescription string `json:"brand_description"`
	IconURL          string `json:"icon_url"`
}

type ClientBrandSearchRequest struct {
	common.SearchRequest
}

type ClientBrandListRequest struct {
	common.PaginationRequest
}
