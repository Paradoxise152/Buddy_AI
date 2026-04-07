package response

import "time"

// ClientBenefitSummary 客户权益列表项
type ClientBenefitSummary struct {
	ID                 uint   `json:"id"`
	BenefitName        string `json:"benefit_name"`
	BenefitDescription string `json:"benefit_description"`
	BenefitQuota       int    `json:"benefit_quota"`
	BenefitPrice       int64  `json:"benefit_price"`
	Enabled            bool   `json:"enabled"`
}

// ClientBenefitDetail 客户权益详情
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

// UserBenefitSummary 用户权益列表项
type UserBenefitSummary struct {
	ID                 uint   `json:"id"`
	BenefitName        string `json:"benefit_name"`
	BenefitDescription string `json:"benefit_description"`
	BenefitValidDays   int    `json:"benefit_valid_days"`
	BenefitQuota       int    `json:"benefit_quota"`
	BenefitPrice       int64  `json:"benefit_price"`
	Enabled            bool   `json:"enabled"`
}

// UserBenefitDetail 用户权益详情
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
