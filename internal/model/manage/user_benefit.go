package manage

import (
	"gorm.io/gorm"
)

// 用户权益表，记录用户系统可购买的权益
// 比如用户购买了一个月的权益（每天10次），那么权益时长就是30天，权益配额是10次
type UserBenefit struct {
	gorm.Model
	// BenefitID removed, use gorm.Model.ID
	BenefitName        string `json:"benefit_name" gorm:"type:varchar(100);not null;comment:权益名称"`
	BenefitDescription string `json:"benefit_description" gorm:"type:varchar(255);not null;comment:权益描述"`
	BenefitValidDays   int    `json:"benefit_valid_days" gorm:"type:int(11);not null;comment:权益时长(天)"`
	BenefitQuota       int    `json:"benefit_quota" gorm:"type:int(11);not null;comment:权益配额（每天）"`
	BenefitPrice       int64  `json:"benefit_price" gorm:"type:bigint;not null;comment:权益价格(分)"`
	Enabled            bool   `json:"enabled" gorm:"type:tinyint(1);not null;default:0;comment:是否启用"`
}

func (UserBenefit) TableName() string {
	return "asp_user_benefits"
}
