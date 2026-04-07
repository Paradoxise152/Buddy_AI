package request

import common "ASP/internal/api/v1/DTO/common"

type CreateDeviceRequest struct {
	Board         string `json:"board" binding:"required" example:"esp32-s3"`
	Name          string `json:"name" binding:"required" example:"Living Room Device"`
	MacAddress    string `json:"mac_address" binding:"required" example:"00:11:22:33:44:55"`
	SN            string `json:"sn" binding:"required" example:"SN12345678"`
	IsActivated   bool   `json:"is_activated" example:"false"`
	DeviceModelID uint   `json:"device_model_id" binding:"required" example:"1"`
}

type UpdateDeviceRequest struct {
	Board         *string `json:"board" example:"esp32-s3"`
	Name          *string `json:"name" example:"Living Room Device"`
	SN            *string `json:"sn" example:"SN12345678"`
	DeviceModelID *uint   `json:"device_model_id" example:"1"`
	IsActivated   *bool   `json:"is_activated" example:"false"`
}

type DeviceListRequest struct {
	common.PaginationRequest
	DeviceModelID *uint `json:"device_model_id" form:"device_model_id"`
}

type SetDeviceAgentRequest struct {
	DeviceID string `json:"device_id" binding:"required"`
	AgentID  string `json:"agent_id" binding:"required"`
}
