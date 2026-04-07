package manage

import (
	"gorm.io/gorm"
)

// 用户当前额度表：记录每个用户当期的配额及剩余可用额度。
// 重置机制：以 NextResetTime 字段保证全球各时区都在本地 0 点统一刷新。
// 业务重置逻辑：当系统时间 ≥ NextResetTime 时，
//   1. 将 RemainQuota 恢复为 Quota（即当期全额额度）；
//   2. 将 NextResetTime 更新为“下一个本地 0 点”对应的时间戳（Unix 秒）。
// 通过这种方式，无论用户身处哪个时区，都能在当地午夜自动完成额度重置。

type UserQuota struct {
	gorm.Model
	UserID        uint  `json:"user_id" gorm:"not null;uniqueIndex;comment:用户ID"`
	User          User  `json:"user" gorm:"foreignKey:UserID;references:ID;comment:用户"`
	Quota         int   `json:"quota" gorm:"type:int(11);not null;default:0;comment:权益配额"`
	NextResetTime int64 `json:"next_reset_time" gorm:"type:bigint(20);not null;default:0;comment:下一次重置时间"`
	RemainQuota   int   `json:"remain_quota" gorm:"type:int(11);not null;default:0;comment:剩余配额"`
}
