package repo

import (
	"context"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"

	"gorm.io/gorm"
)

type RechargeRecordRepo interface {
	Create(ctx context.Context, record *manage.RechargeRecord) error
	ListByDeviceModelID(ctx context.Context, deviceModelID uint, page common.Page) ([]manage.RechargeRecord, int64, error)
}

type rechargeRecordRepo struct {
	db *gorm.DB
}

func NewRechargeRecordRepo(db *gorm.DB) RechargeRecordRepo {
	return &rechargeRecordRepo{db: db}
}

func (r *rechargeRecordRepo) Create(ctx context.Context, record *manage.RechargeRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

func (r *rechargeRecordRepo) ListByDeviceModelID(ctx context.Context, deviceModelID uint, page common.Page) ([]manage.RechargeRecord, int64, error) {
	var total int64
	var list []manage.RechargeRecord
	tx := r.db.WithContext(ctx).Model(&manage.RechargeRecord{}).Where("device_model_id = ?", deviceModelID)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Preload("ClientBenefit").Scopes(page.Paginate()).Order("created_at DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
