// 用量事实表，记录用户设备的用量，只收集用户信息

package manage

import (
	"time"

	"gorm.io/gorm"
)

type UsageLog struct {
	gorm.Model
	UserID  uint      `json:"user_id" gorm:"not null;comment:用户ID"`
	User    User      `json:"user" gorm:"foreignKey:UserID;references:ID;comment:用户"`
	SN      string    `json:"sn" gorm:"type:varchar(100);not null;comment:设备SN"`
	Time    time.Time `json:"time" gorm:"type:timestamp;not null;comment:时间"`
	AgentID string    `json:"agent" gorm:"type:varchar(100);not null;comment:智能体ID"`
	Usage   int       `json:"usage" gorm:"type:int(11);not null;comment:用量（次）"`
}

func (UsageLog) TableName() string {
	return "asp_usage_logs"
}
