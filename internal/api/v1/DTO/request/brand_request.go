package request

type BrandCreateRequest struct {
	BrandName        string `json:"brand_name" binding:"required"`
	BrandDescription string `json:"brand_description" binding:"required"`
	ClientID         uint   `json:"client_id" binding:"required"`
	IconURL          string `json:"icon_url"`
}

type BrandUpdateRequest struct {
	BrandName        string `json:"brand_name" binding:"omitempty"`
	BrandDescription string `json:"brand_description" binding:"omitempty"`
	IconURL          string `json:"icon_url" binding:"omitempty"`
}
