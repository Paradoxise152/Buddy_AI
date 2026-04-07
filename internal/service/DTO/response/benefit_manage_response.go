package response

import "time"

// 客户权益响应 DTO
type ClientBenefitSummary struct {
	ID                 uint   `json:"id"`
	BenefitName        string `json:"benefit_name"`
	BenefitDescription string `json:"benefit_description"`
	BenefitQuota       int    `json:"benefit_quota"`
	BenefitPrice       int64  `json:"benefit_price"`
	Enabled            bool   `json:"enabled"`
}

type ClientBenefitDetail struct {
	ID                 uint      `json:"id"`
	BenefitName        string    `json:"benefit_name"`
	BenefitDescription string    `json:"benefit_description"`
	BenefitQuota       int       `json:"benefit_quota"`
	BenefitPrice       int64     `json:"benefit_price"`
	Enabled            bool      `json:"enabled"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// 用户权益响应 DTO
type UserBenefitSummary struct {
	ID                 uint   `json:"id"`
	BenefitName        string `json:"benefit_name"`
	BenefitDescription string `json:"benefit_description"`
	BenefitValidDays   int    `json:"benefit_valid_days"`
	BenefitQuota       int    `json:"benefit_quota"`
	BenefitPrice       int64  `json:"benefit_price"`
	Enabled            bool   `json:"enabled"`
}

type UserBenefitDetail struct {
	ID                 uint      `json:"id"`
	BenefitName        string    `json:"benefit_name"`
	BenefitDescription string    `json:"benefit_description"`
	BenefitValidDays   int       `json:"benefit_valid_days"`
	BenefitQuota       int       `json:"benefit_quota"`
	BenefitPrice       int64     `json:"benefit_price"`
	Enabled            bool      `json:"enabled"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
