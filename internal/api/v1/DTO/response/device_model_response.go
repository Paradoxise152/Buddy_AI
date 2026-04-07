package response

import (
	"time"
)

type DeviceModelResponse struct {
	ID                uint      `json:"id"`
	Name              string    `json:"name"`
	BrandID           uint      `json:"brand_id"`
	BrandName         string    `json:"brand_name,omitempty"`
	Board             *string   `json:"board"`
	Status            bool      `json:"status"`
	DefaultAgentID    string    `json:"default_agent_id"`
	DefaultAgentName  string    `json:"default_agent_name"`
	ClientBenefitID   uint      `json:"client_benefit_id"`
	ClientBenefitName string    `json:"client_benefit_name"`
	ImageURLs         []string  `json:"image_urls"`
	BenefitExpireAt   time.Time `json:"benefit_expire_at"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
