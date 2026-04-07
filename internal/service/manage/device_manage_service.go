package manage

import (
	common "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type DeviceManageService interface {
	Create(ctx context.Context, req *request.CreateDeviceRequest) (string, error)
	Update(ctx context.Context, id string, req *request.UpdateDeviceRequest) error
	Enable(ctx context.Context, id string) error
	Disable(ctx context.Context, id string) error
	Activate(ctx context.Context, id string) error
	List(ctx context.Context, req *request.DeviceListRequest) (*common.PageResult[response.DeviceResponse], error)
	GetByMac(ctx context.Context, mac string) (*response.DeviceResponse, error)
	GetBySn(ctx context.Context, sn string) (*response.DeviceResponse, error)

	EnableByMac(ctx context.Context, mac string) error
	EnableBySn(ctx context.Context, sn string) error
	DisableByMac(ctx context.Context, mac string) error
	DisableBySn(ctx context.Context, sn string) error
	ActivateByMac(ctx context.Context, mac string) error
	ActivateBySn(ctx context.Context, sn string) error
}

type deviceManageService struct {
	deviceRepo      repo.DeviceRepo
	deviceModelRepo repo.DeviceModelRepo
}

func NewDeviceManageService(deviceRepo repo.DeviceRepo, deviceModelRepo repo.DeviceModelRepo) DeviceManageService {
	return &deviceManageService{deviceRepo: deviceRepo, deviceModelRepo: deviceModelRepo}
}

func (s *deviceManageService) Create(ctx context.Context, req *request.CreateDeviceRequest) (string, error) {
	// Check DeviceModel
	if _, err := s.deviceModelRepo.GetByID(ctx, req.DeviceModelID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", ErrDeviceModelNotFound
		}
		return "", err
	}

	// Check Mac
	if _, err := s.deviceRepo.GetByMac(ctx, req.MacAddress); err == nil {
		return "", ErrDeviceMacExists
	} else if err != gorm.ErrRecordNotFound {
		return "", err
	}
	// Check SN
	if _, err := s.deviceRepo.GetBySN(ctx, req.SN); err == nil {
		return "", ErrDeviceSnExists
	} else if err != gorm.ErrRecordNotFound {
		return "", err
	}

	// Generate ID
	id := time.Now().UnixNano()
	idStr := fmt.Sprintf("%d", id)

	device := &manage.Device{
		AiDevice: xiaozhi.AiDevice{
			ID:         idStr,
			MacAddress: &req.MacAddress,
			Board:      &req.Board,
			Alias:      &req.Name,
			CreateDate: func() *time.Time { t := time.Now(); return &t }(),
		},
		DeviceExtra: manage.DeviceExtra{
			DeviceID:      idStr,
			DeviceModelID: req.DeviceModelID,
			SN:            req.SN,
			Enabled:       true,
			IsActivated:   req.IsActivated,
		},
	}
	return idStr, s.deviceRepo.Create(ctx, device)
}

func (s *deviceManageService) Update(ctx context.Context, id string, req *request.UpdateDeviceRequest) error {
	existing, err := s.deviceRepo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}

	if req.Board != nil {
		existing.AiDevice.Board = req.Board
	}
	if req.Name != nil {
		existing.AiDevice.Alias = req.Name
	}
	if req.SN != nil {
		existing.DeviceExtra.SN = *req.SN
	}
	if req.DeviceModelID != nil {
		if _, err := s.deviceModelRepo.GetByID(ctx, *req.DeviceModelID); err != nil {
			if err == gorm.ErrRecordNotFound {
				return ErrDeviceModelNotFound
			}
			return err
		}
		existing.DeviceExtra.DeviceModelID = *req.DeviceModelID
	}
	if req.IsActivated != nil {
		existing.DeviceExtra.IsActivated = *req.IsActivated
	}

	return s.deviceRepo.Update(ctx, existing)
}

func (s *deviceManageService) Enable(ctx context.Context, id string) error {
	if _, err := s.deviceRepo.GetByID(ctx, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	return s.deviceRepo.Enable(ctx, id)
}

func (s *deviceManageService) Disable(ctx context.Context, id string) error {
	if _, err := s.deviceRepo.GetByID(ctx, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	return s.deviceRepo.Disable(ctx, id)
}

func (s *deviceManageService) Activate(ctx context.Context, id string) error {
	existing, err := s.deviceRepo.GetByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	existing.DeviceExtra.IsActivated = true
	return s.deviceRepo.Update(ctx, existing)
}

func (s *deviceManageService) List(ctx context.Context, req *request.DeviceListRequest) (*common.PageResult[response.DeviceResponse], error) {
	devices, total, err := s.deviceRepo.List(ctx, req.ToModel(), req.DeviceModelID)
	if err != nil {
		return nil, err
	}

	list := make([]response.DeviceResponse, 0, len(devices))
	for _, d := range devices {
		list = append(list, s.toResponse(&d))
	}

	return &common.PageResult[response.DeviceResponse]{
		List: list,
		Meta: common.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	}, nil
}

func (s *deviceManageService) GetByMac(ctx context.Context, mac string) (*response.DeviceResponse, error) {
	device, err := s.deviceRepo.GetByMac(ctx, mac)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	res := s.toResponse(device)
	return &res, nil
}

func (s *deviceManageService) GetBySn(ctx context.Context, sn string) (*response.DeviceResponse, error) {
	device, err := s.deviceRepo.GetBySN(ctx, sn)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	res := s.toResponse(device)
	return &res, nil
}

func (s *deviceManageService) EnableByMac(ctx context.Context, mac string) error {
	device, err := s.deviceRepo.GetByMac(ctx, mac)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	return s.deviceRepo.Enable(ctx, device.AiDevice.ID)
}

func (s *deviceManageService) EnableBySn(ctx context.Context, sn string) error {
	device, err := s.deviceRepo.GetBySN(ctx, sn)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	return s.deviceRepo.Enable(ctx, device.AiDevice.ID)
}

func (s *deviceManageService) DisableByMac(ctx context.Context, mac string) error {
	device, err := s.deviceRepo.GetByMac(ctx, mac)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	return s.deviceRepo.Disable(ctx, device.AiDevice.ID)
}

func (s *deviceManageService) DisableBySn(ctx context.Context, sn string) error {
	device, err := s.deviceRepo.GetBySN(ctx, sn)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	return s.deviceRepo.Disable(ctx, device.AiDevice.ID)
}

func (s *deviceManageService) ActivateByMac(ctx context.Context, mac string) error {
	device, err := s.deviceRepo.GetByMac(ctx, mac)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	device.DeviceExtra.IsActivated = true
	return s.deviceRepo.Update(ctx, device)
}

func (s *deviceManageService) ActivateBySn(ctx context.Context, sn string) error {
	device, err := s.deviceRepo.GetBySN(ctx, sn)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrDeviceNotFound
		}
		return err
	}
	device.DeviceExtra.IsActivated = true
	return s.deviceRepo.Update(ctx, device)
}

func (s *deviceManageService) toResponse(d *manage.Device) response.DeviceResponse {
	mac := ""
	if d.AiDevice.MacAddress != nil {
		mac = *d.AiDevice.MacAddress
	}
	board := ""
	if d.AiDevice.Board != nil {
		board = *d.AiDevice.Board
	}
	name := ""
	if d.AiDevice.Alias != nil {
		name = *d.AiDevice.Alias
	}

	return response.DeviceResponse{
		ID:              d.AiDevice.ID,
		MacAddress:      mac,
		Board:           board,
		Name:            name,
		SN:              d.DeviceExtra.SN,
		Enabled:         d.DeviceExtra.Enabled,
		IsActivated:     d.DeviceExtra.IsActivated,
		DeviceModelID:   d.DeviceExtra.DeviceModelID,
		CreatedAt:       d.DeviceExtra.CreatedAt,
		UpdatedAt:       d.DeviceExtra.UpdatedAt,
		LastConnectedAt: d.AiDevice.LastConnectedAt,
	}
}
