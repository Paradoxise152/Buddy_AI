package manage

import (
	"gorm.io/gorm"
)

// RechargeRecord 权益充值记录表
// 记录每次充值/续期行为，作为事实表(Fact Table)
type RechargeRecord struct {
	gorm.Model
	DeviceModelID   uint          `json:"device_model_id" gorm:"not null;index:idx_recharge_device_model;comment:充值对象：设备类型ID"`
	ClientBenefitID uint          `json:"client_benefit_id" gorm:"not null;comment:充值时的权益快照ID"`
	ClientBenefit   ClientBenefit `json:"client_benefit" gorm:"foreignKey:ClientBenefitID;references:ID;constraint:-"`
	Amount          int64         `json:"amount" gorm:"type:bigint;not null;comment:充值金额(分)"`
	DurationDays    int           `json:"duration_days" gorm:"type:int;not null;comment:增加的天数"`
	TransactionID   string        `json:"transaction_id" gorm:"type:varchar(100);comment:外部支付流水号"`
	OperatorID      string        `json:"operator_id" gorm:"type:varchar(100);comment:操作人ID"`
	Remark          string        `json:"remark" gorm:"type:varchar(255);comment:备注"`
}

func (RechargeRecord) TableName() string {
	return "asp_recharge_records"
}
