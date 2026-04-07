package response

import "time"

// DeviceModelBenefitStatus 设备权益状态响应
type DeviceModelBenefitStatus struct {
	DeviceModelID   uint      `json:"device_model_id"`
	Valid           bool      `json:"valid"`
	BenefitExpireAt time.Time `json:"benefit_expire_at"`
	ClientBenefitID uint      `json:"client_benefit_id"`
}

// RechargeRecordSummary 充值记录响应
type RechargeRecordSummary struct {
	ID              uint      `json:"id"`
	DeviceModelID   uint      `json:"device_model_id"`
	ClientBenefitID uint      `json:"client_benefit_id"`
	BenefitName     string    `json:"benefit_name"`
	Amount          int64     `json:"amount"`
	DurationDays    int       `json:"duration_days"`
	TransactionID   string    `json:"transaction_id"`
	OperatorID      string    `json:"operator_id"`
	Remark          string    `json:"remark"`
	CreatedAt       time.Time `json:"created_at"`
}
