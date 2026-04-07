package manage

import (
	"gorm.io/gorm"
)

type Brand struct {
	gorm.Model
	BrandName        string `json:"brand_name" gorm:"type:varchar(100);not null;comment:品牌名称"`
	BrandDescription string `json:"brand_description" gorm:"type:varchar(255);not null;comment:品牌描述"`
	IconURL          string `json:"icon_url" gorm:"type:varchar(255);comment:品牌图标URL"`
	ClientID         uint   `json:"client_id" gorm:"not null;comment:客户ID"`
}

func (Brand) TableName() string {
	return "asp_brands"
}
