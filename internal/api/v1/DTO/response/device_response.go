package response

import "time"

type DeviceResponse struct {
	ID              string     `json:"id"`
	MacAddress      string     `json:"mac_address"`
	Board           string     `json:"board"`
	Name            string     `json:"name"`
	SN              string     `json:"sn"`
	Enabled         bool       `json:"enabled"`
	IsActivated     bool       `json:"is_activated"`
	DeviceModelID   uint       `json:"device_model_id"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	LastConnectedAt *time.Time `json:"last_connected_at"`
	AgentID         string     `json:"agent_id,omitempty"`
}
