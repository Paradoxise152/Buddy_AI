package response

import "time"

type BrandSummary struct {
	ID               uint   `json:"id"`
	BrandName        string `json:"brand_name"`
	BrandDescription string `json:"brand_description"`
	IconURL          string `json:"icon_url"`
	ClientID         uint   `json:"client_id"`
}

type BrandDetail struct {
	ID               uint      `json:"id"`
	BrandName        string    `json:"brand_name"`
	BrandDescription string    `json:"brand_description"`
	IconURL          string    `json:"icon_url"`
	ClientID         uint      `json:"client_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
