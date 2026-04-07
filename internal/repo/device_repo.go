package repo

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"context"

	"gorm.io/gorm"
)

type DeviceRepo interface {
	Create(ctx context.Context, device *manage.Device) error
	GetByID(ctx context.Context, id string) (*manage.Device, error)
	GetBySN(ctx context.Context, sn string) (*manage.Device, error)
	GetByMac(ctx context.Context, mac string) (*manage.Device, error)
	List(ctx context.Context, page common.Page, deviceModelID *uint) ([]manage.Device, int64, error)
	ListByUserID(ctx context.Context, userID int64, page common.Page) ([]manage.Device, int64, error)
	ListByClient(ctx context.Context, userID int64, clientID uint, modelID *uint, page common.Page) ([]manage.Device, int64, error)
	GetByCreator(ctx context.Context, creator int64, page common.Page) ([]manage.Device, int64, error)
	Update(ctx context.Context, device *manage.Device) error
	UpdateAgentID(ctx context.Context, id string, agentID string) error
	UpdateAppVersion(ctx context.Context, id string, appVersion string) error
	SetAutoUpdate(ctx context.Context, id string, enable bool) error
	Enable(ctx context.Context, id string) error
	Disable(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

type deviceRepo struct {
	db *gorm.DB
}

func NewDeviceRepo(db *gorm.DB) DeviceRepo {
	return &deviceRepo{db: db}
}

func (r *deviceRepo) Create(ctx context.Context, device *manage.Device) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	ai := device.AiDevice
	if err := tx.Create(&ai).Error; err != nil {
		tx.Rollback()
		return err
	}
	extra := device.DeviceExtra
	extra.DeviceID = ai.ID // Direct assignment, both are strings now
	if err := tx.Create(&extra).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}

func (r *deviceRepo) GetByID(ctx context.Context, id string) (*manage.Device, error) {
	var ai xiaozhi.AiDevice
	if err := r.db.WithContext(ctx).First(&ai, "id = ?", id).Error; err != nil {
		return nil, err
	}
	var extra manage.DeviceExtra
	// Use string ID directly
	_ = r.db.WithContext(ctx).Where("device_id = ?", id).First(&extra).Error

	res := &manage.Device{
		AiDevice:    ai,
		DeviceExtra: extra,
	}
	return res, nil
}

func (r *deviceRepo) GetBySN(ctx context.Context, sn string) (*manage.Device, error) {
	var extra manage.DeviceExtra
	if err := r.db.WithContext(ctx).Where("sn = ?", sn).First(&extra).Error; err != nil {
		return nil, err
	}
	var ai xiaozhi.AiDevice
	if extra.DeviceID != "" {
		_ = r.db.WithContext(ctx).First(&ai, "id = ?", extra.DeviceID).Error
	}
	res := &manage.Device{
		AiDevice:    ai,
		DeviceExtra: extra,
	}
	return res, nil
}

func (r *deviceRepo) GetByMac(ctx context.Context, mac string) (*manage.Device, error) {
	var ai xiaozhi.AiDevice
	if err := r.db.WithContext(ctx).Where("mac_address = ?", mac).First(&ai).Error; err != nil {
		return nil, err
	}
	var extra manage.DeviceExtra
	_ = r.db.WithContext(ctx).Where("device_id = ?", ai.ID).First(&extra).Error

	res := &manage.Device{
		AiDevice:    ai,
		DeviceExtra: extra,
	}
	return res, nil
}

func (r *deviceRepo) List(ctx context.Context, page common.Page, deviceModelID *uint) ([]manage.Device, int64, error) {
	var total int64
	db := r.db.WithContext(ctx)

	// Main Query on DeviceExtra
	query := db.Model(&manage.DeviceExtra{})

	if deviceModelID != nil {
		query = query.Where("device_model_id = ?", *deviceModelID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var extras []manage.DeviceExtra
	if err := query.Scopes(page.Paginate()).Find(&extras).Error; err != nil {
		return nil, 0, err
	}

	// Fetch AiDevices
	aiIDs := make([]string, 0, len(extras))
	for _, e := range extras {
		aiIDs = append(aiIDs, e.DeviceID)
	}

	aiMap := map[string]xiaozhi.AiDevice{}
	if len(aiIDs) > 0 {
		var ais []xiaozhi.AiDevice
		if err := db.Model(&xiaozhi.AiDevice{}).Where("id IN ?", aiIDs).Find(&ais).Error; err != nil {
			return nil, 0, err
		}
		for _, a := range ais {
			aiMap[a.ID] = a
		}
	}

	out := make([]manage.Device, 0, len(extras))
	for _, e := range extras {
		ai, ok := aiMap[e.DeviceID]
		if !ok {
			// Ensure we have at least ID if missing
			ai = xiaozhi.AiDevice{ID: e.DeviceID}
		}
		out = append(out, manage.Device{
			AiDevice:    ai,
			DeviceExtra: e,
		})
	}

	return out, total, nil
}

func (r *deviceRepo) ListByUserID(ctx context.Context, userID int64, page common.Page) ([]manage.Device, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiDevice{}).Where("user_id = ?", userID)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var devs []xiaozhi.AiDevice
	if err := db.Scopes(page.Paginate()).Find(&devs).Error; err != nil {
		return nil, 0, err
	}
	deviceIDs := make([]string, 0, len(devs))
	for _, d := range devs {
		deviceIDs = append(deviceIDs, d.ID)
	}
	extraMap := map[string]manage.DeviceExtra{}
	if len(deviceIDs) > 0 {
		var extras []manage.DeviceExtra
		if err := r.db.WithContext(ctx).Where("device_id IN ?", deviceIDs).Find(&extras).Error; err != nil {
			return nil, 0, err
		}
		for _, e := range extras {
			extraMap[e.DeviceID] = e
		}
	}
	out := make([]manage.Device, 0, len(devs))
	for _, d := range devs {
		ex := extraMap[d.ID]
		out = append(out, manage.Device{
			AiDevice:    d,
			DeviceExtra: ex,
		})
	}
	return out, total, nil
}

func (r *deviceRepo) ListByClient(ctx context.Context, userID int64, clientID uint, modelID *uint, page common.Page) ([]manage.Device, int64, error) {
	var total int64
	db := r.db.WithContext(ctx)

	// Subquery for UserID filter on AiDevice
	subQuery := db.Model(&xiaozhi.AiDevice{}).Select("id").Where("user_id = ?", userID)

	// Main Query on DeviceExtra with Joins to validate Client ownership via Brand
	query := db.Model(&manage.DeviceExtra{}).
		Joins("JOIN asp_device_models dm ON dm.id = asp_device_extras.device_model_id").
		Joins("JOIN asp_brands b ON b.id = dm.brand_id").
		Where("asp_device_extras.device_id IN (?)", subQuery).
		Where("b.client_id = ?", clientID)

	if modelID != nil {
		query = query.Where("asp_device_extras.device_model_id = ?", *modelID)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var extras []manage.DeviceExtra
	if err := query.Scopes(page.Paginate()).Find(&extras).Error; err != nil {
		return nil, 0, err
	}

	// Fetch AiDevices
	aiIDs := make([]string, 0, len(extras))
	for _, e := range extras {
		aiIDs = append(aiIDs, e.DeviceID)
	}

	aiMap := map[string]xiaozhi.AiDevice{}
	if len(aiIDs) > 0 {
		var ais []xiaozhi.AiDevice
		if err := db.Model(&xiaozhi.AiDevice{}).Where("id IN ?", aiIDs).Find(&ais).Error; err != nil {
			return nil, 0, err
		}
		for _, a := range ais {
			aiMap[a.ID] = a
		}
	}

	out := make([]manage.Device, 0, len(extras))
	for _, e := range extras {
		ai, ok := aiMap[e.DeviceID]
		if !ok {
			// Ensure we have at least ID if missing
			ai = xiaozhi.AiDevice{ID: e.DeviceID}
		}
		out = append(out, manage.Device{
			AiDevice:    ai,
			DeviceExtra: e,
		})
	}

	return out, total, nil
}

func (r *deviceRepo) GetByCreator(ctx context.Context, creator int64, page common.Page) ([]manage.Device, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&xiaozhi.AiDevice{}).Where("creator = ?", creator)
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var devs []xiaozhi.AiDevice
	if err := db.Scopes(page.Paginate()).Find(&devs).Error; err != nil {
		return nil, 0, err
	}
	deviceIDs := make([]string, 0, len(devs))
	for _, d := range devs {
		deviceIDs = append(deviceIDs, d.ID)
	}
	extraMap := map[string]manage.DeviceExtra{}
	if len(deviceIDs) > 0 {
		var extras []manage.DeviceExtra
		if err := r.db.WithContext(ctx).Where("device_id IN ?", deviceIDs).Find(&extras).Error; err != nil {
			return nil, 0, err
		}
		for _, e := range extras {
			extraMap[e.DeviceID] = e
		}
	}
	out := make([]manage.Device, 0, len(devs))
	for _, d := range devs {
		ex := extraMap[d.ID]
		out = append(out, manage.Device{
			AiDevice:    d,
			DeviceExtra: ex,
		})
	}
	return out, total, nil
}

func (r *deviceRepo) Update(ctx context.Context, device *manage.Device) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	if err := tx.Save(&device.AiDevice).Error; err != nil {
		tx.Rollback()
		return err
	}
	devID := device.AiDevice.ID
	if devID == "" {
		devID = device.DeviceExtra.DeviceID
	}
	var existing manage.DeviceExtra
	err := tx.Where("device_id = ?", devID).First(&existing).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		tx.Rollback()
		return err
	}
	if err == gorm.ErrRecordNotFound {
		newExtra := manage.DeviceExtra{
			DeviceID:      devID,
			DeviceModelID: device.DeviceExtra.DeviceModelID,
			SN:            device.DeviceExtra.SN,
			Enabled:       device.DeviceExtra.Enabled,
			IsActivated:   device.DeviceExtra.IsActivated,
			Extra:         device.DeviceExtra.Extra,
		}
		if err := tx.Create(&newExtra).Error; err != nil {
			tx.Rollback()
			return err
		}
	} else {
		if err := tx.Model(&manage.DeviceExtra{}).Where("device_id = ?", devID).
			Updates(map[string]interface{}{
				"device_model_id": device.DeviceExtra.DeviceModelID,
				"sn":              device.DeviceExtra.SN,
				"enabled":         device.DeviceExtra.Enabled,
				"is_activated":    device.DeviceExtra.IsActivated,
				"extra":           device.DeviceExtra.Extra,
			}).Error; err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit().Error
}

func (r *deviceRepo) UpdateAgentID(ctx context.Context, id string, agentID string) error {
	return r.db.WithContext(ctx).Model(&xiaozhi.AiDevice{}).Where("id = ?", id).Update("agent_id", agentID).Error
}

func (r *deviceRepo) UpdateAppVersion(ctx context.Context, id string, appVersion string) error {
	return r.db.WithContext(ctx).Model(&xiaozhi.AiDevice{}).Where("id = ?", id).Update("app_version", appVersion).Error
}

func (r *deviceRepo) SetAutoUpdate(ctx context.Context, id string, enable bool) error {
	val := 0
	if enable {
		val = 1
	}
	return r.db.WithContext(ctx).Model(&xiaozhi.AiDevice{}).Where("id = ?", id).Update("auto_update", val).Error
}

func (r *deviceRepo) Enable(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&manage.DeviceExtra{}).Where("device_id = ?", id).Update("enabled", true).Error
}

func (r *deviceRepo) Disable(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&manage.DeviceExtra{}).Where("device_id = ?", id).Update("enabled", false).Error
}

func (r *deviceRepo) Delete(ctx context.Context, id string) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Soft delete DeviceExtra
	if err := tx.Where("device_id = ?", id).Delete(&manage.DeviceExtra{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// Hard delete AiDevice (as per original logic, though inconsistent with Soft Delete comment in repo)
	if err := tx.Delete(&xiaozhi.AiDevice{}, "id = ?", id).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}
