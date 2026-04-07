package response

import "time"

type ClientBrandResponse struct {
	ID               uint      `json:"id"`
	BrandName        string    `json:"brand_name"`
	BrandDescription string    `json:"brand_description"`
	IconURL          string    `json:"icon_url"`
	DeviceTypeCount  int64     `json:"device_type_count"`
	DeviceCount      int64     `json:"device_count"`
	CreatedAt        time.Time `json:"created_at"`
}
