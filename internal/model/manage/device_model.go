package manage

import (
	xiaozhi "ASP/internal/model/xiaozhi"
	"time"

	"gorm.io/gorm"
)

/*
	设备类型，一个品牌有多个设备类型
*/

type DeviceModel struct {
	gorm.Model
	// DeviceTypeID removed, use gorm.Model.ID
	Name           string          `json:"name" gorm:"type:varchar(100);not null;comment:设备类型名称;index:idx_asp_device_models_name"`
	BrandID        uint            `json:"brand_id" gorm:"not null;comment:品牌ID"`
	Brand          Brand           `json:"brand" gorm:"foreignKey:BrandID;references:ID;comment:品牌"`
	Board          *string         `json:"board" gorm:"type:varchar(50);comment:设备硬件型号"`
	Status         bool            `json:"status" gorm:"type:tinyint(1);default:1;comment:状态：0停用 1启用;index:idx_device_model_status"`
	DefaultAgentID string          `json:"default_agent_id" gorm:"type:varchar(32);not null;comment:默认智能体ID"`
	DefaultAgent   xiaozhi.AiAgent `json:"default_agent" gorm:"foreignKey:DefaultAgentID;references:ID;constraint:-;comment:默认智能体"`
	ImageURLs      StringList      `json:"image_urls" gorm:"type:json;comment:样例图URL列表"`
	// 客户为该品牌的客户提供的权益继承到该设备类型中
	ClientBenefit   ClientBenefit `json:"client_benefit" gorm:"foreignKey:ClientBenefitID;references:ID;constraint:-;comment:客户权益"`
	ClientBenefitID uint          `json:"client_benefit_id" gorm:"not null;comment:客户权益ID"`
	BenefitExpireAt time.Time     `json:"benefit_expire_at" gorm:"type:datetime;comment:权益过期时间"`
}

func (DeviceModel) TableName() string {
	return "asp_device_models"
}
