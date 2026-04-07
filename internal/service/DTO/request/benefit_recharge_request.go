package request

type DeviceModelRechargeRequest struct {
	DeviceModelID   uint   `json:"device_model_id" binding:"required"`
	ClientBenefitID uint   `json:"client_benefit_id" binding:"required"`
	Amount          int64  `json:"amount" binding:"min=0"`
	DurationDays    int    `json:"duration_days" binding:"min=1"`
	TransactionID   string `json:"transaction_id"`
	OperatorID      string `json:"operator_id"`
	Remark          string `json:"remark"`
}

type DeviceModelBenefitCheckRequest struct {
	DeviceModelID uint `json:"device_model_id" binding:"required"`
}
