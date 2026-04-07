package manage

import (
	DTO "ASP/internal/api/v1/DTO/common"
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/manage"
	"ASP/internal/model/xiaozhi"
	"ASP/internal/repo"
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ClientDeviceService interface {
	List(ctx context.Context, clientID uint, modelID *uint, req DTO.PaginationRequest) (*DTO.PageResult[response.DeviceResponse], error)
	Create(ctx context.Context, clientID uint, req *request.CreateDeviceRequest) (string, error)
	Update(ctx context.Context, clientID uint, id string, req *request.UpdateDeviceRequest) error
	Enable(ctx context.Context, clientID uint, id string) error
	Disable(ctx context.Context, clientID uint, id string) error
	SetAgent(ctx context.Context, clientID uint, req *request.SetDeviceAgentRequest) error
}

type clientDeviceService struct {
	deviceRepo      repo.DeviceRepo
	clientRepo      repo.ClientRepo
	agentRepo       repo.AgentRepo
	deviceModelRepo repo.DeviceModelRepo
}

func NewClientDeviceService(deviceRepo repo.DeviceRepo, clientRepo repo.ClientRepo, agentRepo repo.AgentRepo, deviceModelRepo repo.DeviceModelRepo) ClientDeviceService {
	return &clientDeviceService{
		deviceRepo:      deviceRepo,
		clientRepo:      clientRepo,
		agentRepo:       agentRepo,
		deviceModelRepo: deviceModelRepo,
	}
}

func (s *clientDeviceService) getXiaozhiUserID(ctx context.Context, clientID uint) (int64, error) {
	client, err := s.clientRepo.GetByID(ctx, clientID)
	if err != nil {
		return 0, err
	}
	return int64(client.XiaozhiUserID), nil
}

func (s *clientDeviceService) checkDeviceOwnership(ctx context.Context, userID int64, deviceID string) (*manage.Device, error) {
	device, err := s.deviceRepo.GetByID(ctx, deviceID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrDeviceNotFound
		}
		return nil, err
	}
	// Check if device belongs to user
	// AiDevice.UserID is *int64
	if device.AiDevice.UserID == nil || *device.AiDevice.UserID != userID {
		return nil, errors.New("permission denied: device does not belong to user")
	}
	return device, nil
}

func (s *clientDeviceService) List(ctx context.Context, clientID uint, modelID *uint, req DTO.PaginationRequest) (*DTO.PageResult[response.DeviceResponse], error) {
	userID, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return nil, err
	}

	page := req.ToModel()
	devices, total, err := s.deviceRepo.ListByClient(ctx, userID, clientID, modelID, page)
	if err != nil {
		return nil, err
	}

	res := make([]response.DeviceResponse, 0, len(devices))
	for _, d := range devices {
		res = append(res, s.toResponse(&d))
	}

	return &DTO.PageResult[response.DeviceResponse]{
		List: res,
		Meta: DTO.PaginationMeta{
			Page:     req.Page,
			PageSize: req.PageSize,
			Total:    total,
		},
	}, nil
}

func (s *clientDeviceService) Create(ctx context.Context, clientID uint, req *request.CreateDeviceRequest) (string, error) {
	userID, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return "", err
	}

	// Validate DeviceModel ownership
	if _, err := s.deviceModelRepo.GetByIDAndClient(ctx, req.DeviceModelID, clientID); err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", ErrDeviceModelNotFound
		}
		return "", err
	}

	// Check MAC uniqueness
	if _, err := s.deviceRepo.GetByMac(ctx, req.MacAddress); err == nil {
		return "", ErrDeviceMacExists
	} else if err != gorm.ErrRecordNotFound {
		return "", err
	}

	// Check SN uniqueness
	if _, err := s.deviceRepo.GetBySN(ctx, req.SN); err == nil {
		return "", ErrDeviceSnExists
	} else if err != gorm.ErrRecordNotFound {
		return "", err
	}

	// Use nanosecond timestamp as ID
	id := time.Now().UnixNano()
	idStr := fmt.Sprintf("%d", id)
	now := time.Now()

	device := &manage.Device{
		AiDevice: xiaozhi.AiDevice{
			ID:         idStr,
			MacAddress: &req.MacAddress,
			Board:      &req.Board,
			Alias:      &req.Name,
			UserID:     &userID,
			CreateDate: &now,
		},
		DeviceExtra: manage.DeviceExtra{
			DeviceID:      idStr,
			DeviceModelID: req.DeviceModelID,
			SN:            req.SN,
			Enabled:       true,
			IsActivated:   req.IsActivated,
		},
	}

	if err := s.deviceRepo.Create(ctx, device); err != nil {
		return "", err
	}
	return idStr, nil
}

func (s *clientDeviceService) Update(ctx context.Context, clientID uint, id string, req *request.UpdateDeviceRequest) error {
	userID, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return err
	}

	device, err := s.checkDeviceOwnership(ctx, userID, id)
	if err != nil {
		return err
	}

	if req.Board != nil {
		device.AiDevice.Board = req.Board
	}
	if req.Name != nil {
		device.AiDevice.Alias = req.Name
	}
	if req.SN != nil {
		device.DeviceExtra.SN = *req.SN
	}
	if req.DeviceModelID != nil {
		// Validate DeviceModel ownership
		if _, err := s.deviceModelRepo.GetByIDAndClient(ctx, *req.DeviceModelID, clientID); err != nil {
			if err == gorm.ErrRecordNotFound {
				return ErrDeviceModelNotFound
			}
			return err
		}
		device.DeviceExtra.DeviceModelID = *req.DeviceModelID
	}
	if req.IsActivated != nil {
		device.DeviceExtra.IsActivated = *req.IsActivated
	}

	return s.deviceRepo.Update(ctx, device)
}

func (s *clientDeviceService) Enable(ctx context.Context, clientID uint, id string) error {
	userID, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return err
	}
	if _, err := s.checkDeviceOwnership(ctx, userID, id); err != nil {
		return err
	}
	return s.deviceRepo.Enable(ctx, id)
}

func (s *clientDeviceService) Disable(ctx context.Context, clientID uint, id string) error {
	userID, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return err
	}
	if _, err := s.checkDeviceOwnership(ctx, userID, id); err != nil {
		return err
	}
	return s.deviceRepo.Disable(ctx, id)
}

func (s *clientDeviceService) SetAgent(ctx context.Context, clientID uint, req *request.SetDeviceAgentRequest) error {
	userID, err := s.getXiaozhiUserID(ctx, clientID)
	if err != nil {
		return err
	}

	// Check Device Ownership
	if _, err := s.checkDeviceOwnership(ctx, userID, req.DeviceID); err != nil {
		return err
	}

	// Check Agent Ownership
	agent, err := s.agentRepo.GetByID(ctx, req.AgentID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errors.New("agent not found")
		}
		return err
	}
	if agent.AiAgent.UserID == nil || *agent.AiAgent.UserID != userID {
		return errors.New("permission denied: agent does not belong to user")
	}

	// Check Agent Audit Status
	if agent.AgentExtra.AuditStatus != 2 {
		return errors.New("agent is not approved")
	}

	return s.deviceRepo.UpdateAgentID(ctx, req.DeviceID, req.AgentID)
}

func (s *clientDeviceService) toResponse(d *manage.Device) response.DeviceResponse {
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
	agentID := ""
	if d.AiDevice.AgentID != nil {
		agentID = *d.AiDevice.AgentID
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
		AgentID:         agentID,
	}
}
