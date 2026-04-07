package request

// DeviceModelRechargeRequest 设备权益充值请求
// 注意: operator_id 将自动从 JWT token 中提取，无需手动传入
type DeviceModelRechargeRequest struct {
	DeviceModelID   uint   `json:"device_model_id" binding:"required"`
	ClientBenefitID uint   `json:"client_benefit_id" binding:"required"`
	Amount          int64  `json:"amount" binding:"min=0"`
	DurationDays    int    `json:"duration_days" binding:"min=1"`
	TransactionID   string `json:"transaction_id"`
	Remark          string `json:"remark"`
}
