package request

// ClientBenefitCreateRequest 用于创建客户权益
type ClientBenefitCreateRequest struct {
	BenefitName        string `json:"benefit_name" binding:"required"`
	BenefitDescription string `json:"benefit_description" binding:"required"`
	BenefitQuota       int    `json:"benefit_quota" binding:"required,gt=0"`
	BenefitPrice       int64  `json:"benefit_price" binding:"required"`
	Enabled            bool   `json:"enabled"`
}

// ClientBenefitUpdateRequest 用于更新客户权益
type ClientBenefitUpdateRequest struct {
	BenefitName        string `json:"benefit_name" binding:"omitempty"`
	BenefitDescription string `json:"benefit_description" binding:"omitempty"`
	BenefitQuota       int    `json:"benefit_quota" binding:"omitempty,gt=0"`
	BenefitPrice       int64  `json:"benefit_price" binding:"omitempty"`
	Enabled            *bool  `json:"enabled" binding:"omitempty"`
}

// UserBenefitCreateRequest 用于创建用户权益
type UserBenefitCreateRequest struct {
	BenefitName        string `json:"benefit_name" binding:"required"`
	BenefitDescription string `json:"benefit_description" binding:"required"`
	BenefitValidDays   int    `json:"benefit_valid_days" binding:"required,gt=0"`
	BenefitQuota       int    `json:"benefit_quota" binding:"required,gt=0"`
	BenefitPrice       int64  `json:"benefit_price" binding:"required"`
	Enabled            bool   `json:"enabled"`
}

// UserBenefitUpdateRequest 用于更新用户权益
type UserBenefitUpdateRequest struct {
	BenefitName        string `json:"benefit_name" binding:"omitempty"`
	BenefitDescription string `json:"benefit_description" binding:"omitempty"`
	BenefitValidDays   int    `json:"benefit_valid_days" binding:"omitempty,gt=0"`
	BenefitQuota       int    `json:"benefit_quota" binding:"omitempty,gt=0"`
	BenefitPrice       int64  `json:"benefit_price" binding:"omitempty"`
	Enabled            *bool  `json:"enabled" binding:"omitempty"`
}
