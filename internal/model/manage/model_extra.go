package manage

import (
	"gorm.io/gorm"
)

type ModelExtra struct {
	gorm.Model
}

func (m *ModelExtra) TableName() string {
	return "asp_model_extra"
}
