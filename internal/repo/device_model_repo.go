package repo

import (
	"context"

	"ASP/internal/model/common"
	"ASP/internal/model/manage"

	"gorm.io/gorm"
)

type DeviceModelRepo interface {
	Create(ctx context.Context, m *manage.DeviceModel) error
	SoftDelete(ctx context.Context, id uint) error
	Enable(ctx context.Context, id uint) error
	Disable(ctx context.Context, id uint) error
	ListByBrandID(ctx context.Context, brandID uint, page common.Page) ([]manage.DeviceModel, int64, error)
	ListByBoard(ctx context.Context, board string, page common.Page) ([]manage.DeviceModel, int64, error)
	ListByClientID(ctx context.Context, clientID uint, page common.Page) ([]manage.DeviceModel, int64, error)
	CountByClientID(ctx context.Context, clientID uint) (int64, error)
	Update(ctx context.Context, m *manage.DeviceModel) error
	GetByID(ctx context.Context, id uint) (*manage.DeviceModel, error)
	GetByIDAndClient(ctx context.Context, id uint, clientID uint) (*manage.DeviceModel, error)
	Search(ctx context.Context, brandID uint, clientID uint, q string, page common.Page) ([]manage.DeviceModel, int64, error)
}

type deviceModelRepo struct {
	db *gorm.DB
}

func NewDeviceModelRepo(db *gorm.DB) DeviceModelRepo {
	return &deviceModelRepo{db: db}
}

func (r *deviceModelRepo) Create(ctx context.Context, m *manage.DeviceModel) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Where("name = ?", m.Name).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return gorm.ErrDuplicatedKey
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *deviceModelRepo) Update(ctx context.Context, m *manage.DeviceModel) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Where("name = ? AND id <> ?", m.Name, m.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return gorm.ErrDuplicatedKey
	}
	return r.db.WithContext(ctx).Omit("Brand", "DefaultAgent", "ClientBenefit").Save(m).Error
}

func (r *deviceModelRepo) GetByID(ctx context.Context, id uint) (*manage.DeviceModel, error) {
	var m manage.DeviceModel
	if err := r.db.WithContext(ctx).Preload("Brand").Preload("DefaultAgent").Preload("ClientBenefit").First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *deviceModelRepo) GetByIDAndClient(ctx context.Context, id uint, clientID uint) (*manage.DeviceModel, error) {
	var m manage.DeviceModel
	if err := r.db.WithContext(ctx).
		Joins("JOIN asp_brands b ON b.id = asp_device_models.brand_id").
		Where("asp_device_models.id = ? AND b.client_id = ?", id, clientID).
		First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *deviceModelRepo) Search(ctx context.Context, brandID uint, clientID uint, q string, page common.Page) ([]manage.DeviceModel, int64, error) {
	var total int64
	var list []manage.DeviceModel
	tx := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Preload("Brand").Preload("DefaultAgent").Preload("ClientBenefit")

	if brandID > 0 {
		tx = tx.Where("asp_device_models.brand_id = ?", brandID)
	}

	if clientID > 0 {
		// Only join if not already joined? But simpler to always join if needed or check if alias exists?
		// GORM handles joins smartly usually, but explicit Join is better.
		// However, if we filter by brandID, we might not need to join Client if we trust the caller.
		// But requirement says "filter by Client".
		// Note: asp_device_models table doesn't have client_id. It's in asp_brands.
		tx = tx.Joins("JOIN asp_brands b ON b.id = asp_device_models.brand_id").
			Where("b.client_id = ?", clientID)
	}

	if q != "" {
		tx = tx.Where("asp_device_models.name LIKE ?", "%"+q+"%")
	}

	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *deviceModelRepo) SoftDelete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&manage.DeviceModel{}, id).Error
}

func (r *deviceModelRepo) Enable(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Where("id = ?", id).Update("status", true).Error
}

func (r *deviceModelRepo) Disable(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Where("id = ?", id).Update("status", false).Error
}

func (r *deviceModelRepo) ListByBrandID(ctx context.Context, brandID uint, page common.Page) ([]manage.DeviceModel, int64, error) {
	var total int64
	var list []manage.DeviceModel
	tx := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Where("brand_id = ?", brandID)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *deviceModelRepo) CountByClientID(ctx context.Context, clientID uint) (int64, error) {
	var total int64
	tx := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).
		Joins("JOIN asp_brands b ON b.id = asp_device_models.brand_id").
		Where("b.client_id = ?", clientID)
	if err := tx.Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *deviceModelRepo) ListByBoard(ctx context.Context, board string, page common.Page) ([]manage.DeviceModel, int64, error) {
	var total int64
	var list []manage.DeviceModel
	tx := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).Where("board = ?", board)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *deviceModelRepo) ListByClientID(ctx context.Context, clientID uint, page common.Page) ([]manage.DeviceModel, int64, error) {
	var total int64
	var list []manage.DeviceModel
	tx := r.db.WithContext(ctx).Model(&manage.DeviceModel{}).
		Joins("JOIN asp_brands b ON b.id = asp_device_models.brand_id").
		Where("b.client_id = ?", clientID)
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := tx.Scopes(page.Paginate()).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
