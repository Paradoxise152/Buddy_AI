package repo

import (
	"context"

	"ASP/internal/model/manage"
	"gorm.io/gorm"
)

/*
后续在这里添加Redis优化，这里是性能优化的一个方向
*/
type UserQuotaRepo interface {
	Create(ctx context.Context, quota *manage.UserQuota) error
	UpdateQuota(ctx context.Context, userID uint, quota int) error
	UpdateNextResetTime(ctx context.Context, userID uint, ts int64) error
	UpdateRemainQuota(ctx context.Context, userID uint, remain int) error
	HasRemainQuota(ctx context.Context, userID uint) (bool, error)
	DeleteByUserID(ctx context.Context, userID uint) error
	GetByUserID(ctx context.Context, userID uint) (*manage.UserQuota, error)
}

type userQuotaRepo struct {
	db *gorm.DB
}

func NewUserQuotaRepo(db *gorm.DB) UserQuotaRepo {
	return &userQuotaRepo{db: db}
}

func (r *userQuotaRepo) Create(ctx context.Context, quota *manage.UserQuota) error {
	return r.db.WithContext(ctx).Create(quota).Error
}

func (r *userQuotaRepo) UpdateQuota(ctx context.Context, userID uint, quota int) error {
	return r.db.WithContext(ctx).
		Model(&manage.UserQuota{}).
		Where("user_id = ?", userID).
		Update("quota", quota).Error
}

func (r *userQuotaRepo) UpdateNextResetTime(ctx context.Context, userID uint, ts int64) error {
	return r.db.WithContext(ctx).
		Model(&manage.UserQuota{}).
		Where("user_id = ?", userID).
		Update("next_reset_time", ts).Error
}

func (r *userQuotaRepo) UpdateRemainQuota(ctx context.Context, userID uint, remain int) error {
	return r.db.WithContext(ctx).
		Model(&manage.UserQuota{}).
		Where("user_id = ?", userID).
		Update("remain_quota", remain).Error
}

func (r *userQuotaRepo) HasRemainQuota(ctx context.Context, userID uint) (bool, error) {
	var uq manage.UserQuota
	if err := r.db.WithContext(ctx).
		Select("remain_quota").
		Where("user_id = ?", userID).
		First(&uq).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, nil
		}
		return false, err
	}
	return uq.RemainQuota > 0, nil
}

func (r *userQuotaRepo) DeleteByUserID(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&manage.UserQuota{}).Error
}

func (r *userQuotaRepo) GetByUserID(ctx context.Context, userID uint) (*manage.UserQuota, error) {
	var uq manage.UserQuota
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		First(&uq).Error; err != nil {
		return nil, err
	}
	return &uq, nil
}
