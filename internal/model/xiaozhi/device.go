package xiaozhi

import "time"

type AiDevice struct {
	ID              string     `gorm:"primaryKey;type:varchar(32);comment:设备唯一标识" json:"id"`
	UserID          *int64     `gorm:"type:bigint;comment:关联用户 ID" json:"user_id"`
	MacAddress      *string    `gorm:"type:varchar(50);comment:MAC 地址;index:idx_ai_device_created_at" json:"mac_address"`
	LastConnectedAt *time.Time `gorm:"type:datetime;comment:最后连接时间" json:"last_connected_at"`
	AutoUpdate      *int       `gorm:"type:tinyint unsigned;default:0;comment:自动更新开关(0 关闭/1 开启)" json:"auto_update"`
	Board           *string    `gorm:"type:varchar(50);comment:设备硬件型号" json:"board"`
	Alias           *string    `gorm:"type:varchar(64);comment:设备别名" json:"alias"`
	AgentID         *string    `gorm:"type:varchar(32);comment:智能体 ID" json:"agent_id"`
	AppVersion      *string    `gorm:"type:varchar(20);comment:固件版本号" json:"app_version"`
	Sort            *uint      `gorm:"type:int unsigned;default:0;comment:排序" json:"sort"`
	Creator         *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate      *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
	Updater         *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate      *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
}

func (AiDevice) TableName() string {
	return "ai_device"
}

type AiOta struct {
	ID           string     `gorm:"primaryKey;type:varchar(32);comment:ID" json:"id"`
	FirmwareName *string    `gorm:"type:varchar(100);comment:固件名称" json:"firmware_name"`
	Type         *string    `gorm:"type:varchar(50);comment:固件类型" json:"type"`
	Version      *string    `gorm:"type:varchar(50);comment:版本号" json:"version"`
	Size         *int64     `gorm:"type:bigint;comment:文件大小(字节)" json:"size"`
	Remark       *string    `gorm:"type:varchar(500);comment:备注/说明" json:"remark"`
	FirmwarePath *string    `gorm:"type:varchar(255);comment:固件路径" json:"firmware_path"`
	Sort         *uint      `gorm:"type:int unsigned;default:0;comment:排序" json:"sort"`
	Updater      *int64     `gorm:"type:bigint;comment:更新者" json:"updater"`
	UpdateDate   *time.Time `gorm:"type:datetime;comment:更新时间" json:"update_date"`
	Creator      *int64     `gorm:"type:bigint;comment:创建者" json:"creator"`
	CreateDate   *time.Time `gorm:"type:datetime;comment:创建时间" json:"create_date"`
}

func (AiOta) TableName() string {
	return "ai_ota"
}
