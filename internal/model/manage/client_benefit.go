package manage

import (
	"gorm.io/gorm"
)

// 客户权益表，记录系统中的套餐类型
type ClientBenefit struct {
	gorm.Model
	BenefitName        string `json:"benefit_name" gorm:"type:varchar(100);not null;comment:权益名称"`
	BenefitDescription string `json:"benefit_description" gorm:"type:varchar(255);not null;comment:权益描述"`
	BenefitQuota       int    `json:"benefit_quota" gorm:"type:int(11);not null;comment:权益配额（每天）"`
	BenefitPrice       int64  `json:"benefit_price" gorm:"type:bigint;not null;comment:权益价格(分)"`
	Enabled            bool   `json:"enabled" gorm:"type:tinyint(1);not null;default:0;comment:是否启用"`
}

func (ClientBenefit) TableName() string {
	return "asp_client_benefits"
}
