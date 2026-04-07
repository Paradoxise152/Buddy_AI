package repo

import (
	"ASP/internal/model/manage"
	"context"

	"gorm.io/gorm"
)

/*
权益管理
同时支持 ClientBenefit 和 UserBenefit
*/
type BenefitRepo interface {
	// Client Benefit Methods
	CreateClientBenefit(ctx context.Context, benefit *manage.ClientBenefit) error
	GetClientBenefitByID(ctx context.Context, id int64) (*manage.ClientBenefit, error)
	ListClientBenefits(ctx context.Context) ([]*manage.ClientBenefit, error)
	EnableClientBenefit(ctx context.Context, id int64) error
	DisableClientBenefit(ctx context.Context, id int64) error
	UpdateClientBenefitName(ctx context.Context, id int64, name string) error
	UpdateClientBenefitDescription(ctx context.Context, id int64, description string) error
	UpdateClientBenefitQuota(ctx context.Context, id int64, quota int) error
	UpdateClientBenefitPrice(ctx context.Context, id int64, price int64) error
	SoftDeleteClientBenefit(ctx context.Context, id int64) error

	// User Benefit Methods
	CreateUserBenefit(ctx context.Context, benefit *manage.UserBenefit) error
	GetUserBenefitByID(ctx context.Context, id int64) (*manage.UserBenefit, error)
	ListUserBenefits(ctx context.Context) ([]*manage.UserBenefit, error)
	EnableUserBenefit(ctx context.Context, id int64) error
	DisableUserBenefit(ctx context.Context, id int64) error
	UpdateUserBenefitName(ctx context.Context, id int64, name string) error
	UpdateUserBenefitDescription(ctx context.Context, id int64, description string) error
	UpdateUserBenefitQuota(ctx context.Context, id int64, quota int) error
	UpdateUserBenefitValidDays(ctx context.Context, id int64, days int) error
	UpdateUserBenefitPrice(ctx context.Context, id int64, price int64) error
	SoftDeleteUserBenefit(ctx context.Context, id int64) error
}

type benefitRepo struct {
	db *gorm.DB
}

func NewBenefitRepo(db *gorm.DB) BenefitRepo {
	return &benefitRepo{db: db}
}

// ---------------------- Client Benefit Implementation ----------------------

func (r *benefitRepo) CreateClientBenefit(ctx context.Context, benefit *manage.ClientBenefit) error {
	return r.db.WithContext(ctx).Create(benefit).Error
}

func (r *benefitRepo) GetClientBenefitByID(ctx context.Context, id int64) (*manage.ClientBenefit, error) {
	var benefit manage.ClientBenefit
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&benefit).Error; err != nil {
		return nil, err
	}
	return &benefit, nil
}

func (r *benefitRepo) ListClientBenefits(ctx context.Context) ([]*manage.ClientBenefit, error) {
	var benefits []*manage.ClientBenefit
	if err := r.db.WithContext(ctx).Find(&benefits).Error; err != nil {
		return nil, err
	}
	return benefits, nil
}

func (r *benefitRepo) EnableClientBenefit(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&manage.ClientBenefit{}).Where("id = ?", id).Update("enabled", true).Error
}

func (r *benefitRepo) DisableClientBenefit(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&manage.ClientBenefit{}).Where("id = ?", id).Update("enabled", false).Error
}

func (r *benefitRepo) UpdateClientBenefitName(ctx context.Context, id int64, name string) error {
	return r.db.WithContext(ctx).Model(&manage.ClientBenefit{}).Where("id = ?", id).Update("benefit_name", name).Error
}

func (r *benefitRepo) UpdateClientBenefitDescription(ctx context.Context, id int64, description string) error {
	return r.db.WithContext(ctx).Model(&manage.ClientBenefit{}).Where("id = ?", id).Update("benefit_description", description).Error
}

func (r *benefitRepo) UpdateClientBenefitQuota(ctx context.Context, id int64, quota int) error {
	return r.db.WithContext(ctx).Model(&manage.ClientBenefit{}).Where("id = ?", id).Update("benefit_quota", quota).Error
}

func (r *benefitRepo) UpdateClientBenefitPrice(ctx context.Context, id int64, price int64) error {
	return r.db.WithContext(ctx).Model(&manage.ClientBenefit{}).Where("id = ?", id).Update("benefit_price", price).Error
}

func (r *benefitRepo) SoftDeleteClientBenefit(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&manage.ClientBenefit{}, id).Error
}

// ---------------------- User Benefit Implementation ----------------------

func (r *benefitRepo) CreateUserBenefit(ctx context.Context, benefit *manage.UserBenefit) error {
	return r.db.WithContext(ctx).Create(benefit).Error
}

func (r *benefitRepo) GetUserBenefitByID(ctx context.Context, id int64) (*manage.UserBenefit, error) {
	var benefit manage.UserBenefit
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&benefit).Error; err != nil {
		return nil, err
	}
	return &benefit, nil
}

func (r *benefitRepo) ListUserBenefits(ctx context.Context) ([]*manage.UserBenefit, error) {
	var benefits []*manage.UserBenefit
	if err := r.db.WithContext(ctx).Find(&benefits).Error; err != nil {
		return nil, err
	}
	return benefits, nil
}

func (r *benefitRepo) EnableUserBenefit(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&manage.UserBenefit{}).Where("id = ?", id).Update("enabled", true).Error
}

func (r *benefitRepo) DisableUserBenefit(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Model(&manage.UserBenefit{}).Where("id = ?", id).Update("enabled", false).Error
}

func (r *benefitRepo) UpdateUserBenefitName(ctx context.Context, id int64, name string) error {
	return r.db.WithContext(ctx).Model(&manage.UserBenefit{}).Where("id = ?", id).Update("benefit_name", name).Error
}

func (r *benefitRepo) UpdateUserBenefitDescription(ctx context.Context, id int64, description string) error {
	return r.db.WithContext(ctx).Model(&manage.UserBenefit{}).Where("id = ?", id).Update("benefit_description", description).Error
}

func (r *benefitRepo) UpdateUserBenefitQuota(ctx context.Context, id int64, quota int) error {
	return r.db.WithContext(ctx).Model(&manage.UserBenefit{}).Where("id = ?", id).Update("benefit_quota", quota).Error
}

func (r *benefitRepo) UpdateUserBenefitValidDays(ctx context.Context, id int64, days int) error {
	return r.db.WithContext(ctx).Model(&manage.UserBenefit{}).Where("id = ?", id).Update("benefit_valid_days", days).Error
}

func (r *benefitRepo) UpdateUserBenefitPrice(ctx context.Context, id int64, price int64) error {
	return r.db.WithContext(ctx).Model(&manage.UserBenefit{}).Where("id = ?", id).Update("benefit_price", price).Error
}

func (r *benefitRepo) SoftDeleteUserBenefit(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Delete(&manage.UserBenefit{}, id).Error
}
