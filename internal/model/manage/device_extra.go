package manage

import (
	xiaozhi "ASP/internal/model/xiaozhi"

	"gorm.io/gorm"
)

type DeviceExtra struct {
	gorm.Model
	Device        xiaozhi.AiDevice `json:"device" gorm:"foreignKey:DeviceID;references:ID;constraint:-;comment:设备"`
	DeviceModelID uint             `json:"device_model_id" gorm:"not null;comment:设备类型ID"`
	DeviceModel   DeviceModel      `json:"device_model" gorm:"foreignKey:DeviceModelID;references:ID;constraint:-;comment:设备类型"`
	DeviceID      string           `json:"device_id" gorm:"type:varchar(32);not null;comment:设备ID"`
	SN            string           `json:"sn" gorm:"type:varchar(100);not null,uniqueIndex;comment:设备序列号"`
	Enabled       bool             `json:"enabled" gorm:"type:tinyint(1);not null;default:0;comment:是否启用"`
	IsActivated   bool             `json:"is_activated" gorm:"type:tinyint(1);not null;default:0;comment:是否激活"`
	Extra         string           `json:"extra" gorm:"type:text;comment:额外信息（暂时）"`
}

type Device struct {
	xiaozhi.AiDevice
	DeviceExtra
}

func (DeviceExtra) TableName() string {
	return "asp_device_extras"
}
