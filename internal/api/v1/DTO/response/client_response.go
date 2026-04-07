package response

import "time"

type ClientSummary struct {
	ID             uint   `json:"id"`
	ClientUsername string `json:"client_username"`
	ClientEmail    string `json:"client_email"`
	Status         int    `json:"status"`

	DeviceCount uint `json:"device_count"`
}

type ClientDetail struct {
	ID             uint      `json:"id"`
	ClientUsername string    `json:"client_username"`
	ClientEmail    string    `json:"client_email"`
	Status         int       `json:"status"`
	XiaozhiUserID  uint      `json:"xiaozhi_user_id"`
	DeviceCount    uint      `json:"device_count"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
