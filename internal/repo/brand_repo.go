package repo

import (
	"context"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"

	"gorm.io/gorm"
)

type BrandRepo interface {
	// Create 创建
	Create(ctx context.Context, b *manage.Brand) error
	// GetById 根据ID获取
	GetById(ctx context.Context, id uint) (*manage.Brand, error)
	// List 列出所有品牌
	List(ctx context.Context, page common.Page) ([]manage.Brand, int64, error)
	// ListByClientID 根据客户ID列出品牌
	ListByClientID(ctx context.Context, clientID uint, page common.Page) ([]manage.Brand, int64, error)

	// UpdateName 更新名称
	UpdateName(ctx context.Context, id uint, name string) error
	// UpdateDescription 更新描述
	UpdateDescription(ctx context.Context, id uint, desc string) error
	// UpdateIconURL 更新图标URL
	UpdateIconURL(ctx context.Context, id uint, iconURL string) error

	// Search 搜索品牌
	Search(ctx context.Context, keyword string, page common.Page) ([]manage.Brand, int64, error)
	// SoftDelete 软删除
	SoftDelete(ctx context.Context, id uint) error
	CountDevicesByClientID(ctx context.Context, clientID uint) (uint, error)
	CountByClientID(ctx context.Context, clientID uint) (int64, error)
	CountDeviceModelsByBrandID(ctx context.Context, brandID uint) (int64, error)
	CountDevicesByBrandID(ctx context.Context, brandID uint) (int64, error)
	SearchByClientID(ctx context.Context, clientID uint, keyword string, page common.Page) ([]manage.Brand, int64, error)
}

type brandRepo struct {
	db *gorm.DB
}

func NewBrandRepo(db *gorm.DB) BrandRepo {
	return &brandRepo{db: db}
}

func (r *brandRepo) Create(ctx context.Context, b *manage.Brand) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *brandRepo) GetById(ctx context.Context, id uint) (*manage.Brand, error) {
	var br manage.Brand
	if err := r.db.WithContext(ctx).First(&br, id).Error; err != nil {
		return nil, err
	}
	return &br, nil
}

func (r *brandRepo) List(ctx context.Context, page common.Page) ([]manage.Brand, int64, error) {
	var total int64
	var list []manage.Brand
	tx := r.db.WithContext(ctx).Model(&manage.Brand{})
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *brandRepo) Search(ctx context.Context, keyword string, page common.Page) ([]manage.Brand, int64, error) {
	var total int64
	var list []manage.Brand
	tx := r.db.WithContext(ctx).Model(&manage.Brand{}).Where("brand_name LIKE ?", "%"+keyword+"%")
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *brandRepo) ListByClientID(ctx context.Context, clientID uint, page common.Page) ([]manage.Brand, int64, error) {
	var total int64
	var list []manage.Brand
	tx := r.db.WithContext(ctx).Model(&manage.Brand{}).Where("client_id = ?", clientID)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *brandRepo) UpdateName(ctx context.Context, id uint, name string) error {
	return r.db.WithContext(ctx).Model(&manage.Brand{}).Where("id = ?", id).Update("brand_name", name).Error
}

func (r *brandRepo) UpdateDescription(ctx context.Context, id uint, desc string) error {
	return r.db.WithContext(ctx).Model(&manage.Brand{}).Where("id = ?", id).Update("brand_description", desc).Error
}

func (r *brandRepo) UpdateIconURL(ctx context.Context, id uint, iconURL string) error {
	return r.db.WithContext(ctx).Model(&manage.Brand{}).Where("id = ?", id).Update("icon_url", iconURL).Error
}

func (r *brandRepo) SoftDelete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&manage.Brand{}, id).Error
}

func (r *brandRepo) CountDevicesByClientID(ctx context.Context, clientID uint) (uint, error) {
	var count int64
	tx := r.db.WithContext(ctx).
		Model(&manage.DeviceExtra{}).
		Joins("JOIN asp_device_models dm ON dm.id = asp_device_extras.device_model_id").
		Joins("JOIN asp_brands b ON b.id = dm.brand_id").
		Where("b.client_id = ?", clientID)
	if err := tx.Count(&count).Error; err != nil {
		return 0, err
	}
	if count < 0 {
		count = 0
	}
	return uint(count), nil
}

func (r *brandRepo) CountByClientID(ctx context.Context, clientID uint) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&manage.Brand{}).Where("client_id = ?", clientID).Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *brandRepo) CountDeviceModelsByBrandID(ctx context.Context, brandID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Where("brand_id = ?", brandID).Count(&count).Error
	return count, err
}

func (r *brandRepo) SearchByClientID(ctx context.Context, clientID uint, keyword string, page common.Page) ([]manage.Brand, int64, error) {
	var total int64
	var list []manage.Brand
	tx := r.db.WithContext(ctx).Model(&manage.Brand{}).
		Where("client_id = ?", clientID).
		Where("brand_name LIKE ?", "%"+keyword+"%")

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *brandRepo) CountDevicesByBrandID(ctx context.Context, brandID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&manage.DeviceExtra{}).
		Joins("JOIN asp_device_models ON asp_device_models.id = asp_device_extras.device_model_id").
		Where("asp_device_models.brand_id = ?", brandID).
		Count(&count).Error
	return count, err
}
