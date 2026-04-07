package request

// 客户权益请求 DTO
type ClientBenefitIDRequest struct {
	ID uint `json:"id"`
}

type ClientBenefitCreateRequest struct {
	BenefitName        string `json:"benefit_name"`
	BenefitDescription string `json:"benefit_description"`
	BenefitQuota       int    `json:"benefit_quota"`
	BenefitPrice       int64  `json:"benefit_price"`
	Enabled            bool   `json:"enabled"`
}

type ClientBenefitUpdateNameRequest struct {
	ID          uint   `json:"id"`
	BenefitName string `json:"benefit_name"`
}

type ClientBenefitUpdateDescriptionRequest struct {
	ID                 uint   `json:"id"`
	BenefitDescription string `json:"benefit_description"`
}

type ClientBenefitUpdateQuotaRequest struct {
	ID           uint `json:"id"`
	BenefitQuota int  `json:"benefit_quota"`
}

type ClientBenefitUpdatePriceRequest struct {
	ID           uint  `json:"id"`
	BenefitPrice int64 `json:"benefit_price"`
}

// 用户权益请求 DTO
type UserBenefitIDRequest struct {
	ID uint `json:"id"`
}

type UserBenefitCreateRequest struct {
	BenefitName        string `json:"benefit_name"`
	BenefitDescription string `json:"benefit_description"`
	BenefitValidDays   int    `json:"benefit_valid_days"`
	BenefitQuota       int    `json:"benefit_quota"`
	BenefitPrice       int64  `json:"benefit_price"`
	Enabled            bool   `json:"enabled"`
}

type UserBenefitUpdateNameRequest struct {
	ID          uint   `json:"id"`
	BenefitName string `json:"benefit_name"`
}

type UserBenefitUpdateDescriptionRequest struct {
	ID                 uint   `json:"id"`
	BenefitDescription string `json:"benefit_description"`
}

type UserBenefitUpdateValidDaysRequest struct {
	ID               uint `json:"id"`
	BenefitValidDays int  `json:"benefit_valid_days"`
}

type UserBenefitUpdateQuotaRequest struct {
	ID           uint `json:"id"`
	BenefitQuota int  `json:"benefit_quota"`
}

type UserBenefitUpdatePriceRequest struct {
	ID           uint  `json:"id"`
	BenefitPrice int64 `json:"benefit_price"`
}
