package manage

import (
	"gorm.io/gorm"
	// xiaozhi "ASP/internal/model/xiaozhi"
)

// UserDevice 用户设备关联表
type UserDevice struct {
	gorm.Model
	// Device   xiaozhi.AiDevice `json:"device" gorm:"foreignKey:DeviceID;references:ID;comment:设备"`
	// User User `json:"user" gorm:"foreignKey:UserID;references:ID;comment:用户"`
	UserID   uint   `json:"user_id" gorm:"not null;comment:用户ID"`
	DeviceID string `json:"device_id" gorm:"type:varchar(32);not null;comment:设备ID"`
}

func (UserDevice) TableName() string {
	return "asp_user_devices"
}
