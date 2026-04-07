package manage

import (
	"context"
	"errors"

	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/repo"

	"gorm.io/gorm"
)

type ClientDeviceModelService interface {
	Create(ctx context.Context, clientID uint, req request.ClientDeviceModelCreateRequest) error
	Update(ctx context.Context, clientID uint, id uint, req request.ClientDeviceModelUpdateRequest) error
	Delete(ctx context.Context, clientID uint, id uint) error
	Get(ctx context.Context, clientID uint, id uint) (*response.DeviceModelResponse, error)
	Search(ctx context.Context, clientID uint, req request.ClientDeviceModelSearchRequest) ([]response.DeviceModelResponse, int64, error)
	ListByBrand(ctx context.Context, clientID uint, brandID uint, req request.ClientDeviceModelListByBrandRequest) ([]response.DeviceModelResponse, int64, error)
}

type clientDeviceModelService struct {
	repo       repo.DeviceModelRepo
	brandRepo  repo.BrandRepo
	deviceRepo repo.DeviceRepo
	agentRepo  repo.AgentRepo
}

func NewClientDeviceModelService(
	repo repo.DeviceModelRepo,
	brandRepo repo.BrandRepo,
	deviceRepo repo.DeviceRepo,
	agentRepo repo.AgentRepo,
) ClientDeviceModelService {
	return &clientDeviceModelService{
		repo:       repo,
		brandRepo:  brandRepo,
		deviceRepo: deviceRepo,
		agentRepo:  agentRepo,
	}
}

func (s *clientDeviceModelService) Create(ctx context.Context, clientID uint, req request.ClientDeviceModelCreateRequest) error {
	// 1. Verify Brand belongs to Client
	brand, err := s.brandRepo.GetById(ctx, req.BrandID)
	if err != nil {
		return err
	}
	if brand.ClientID != clientID {
		return errors.New("permission denied: brand does not belong to client")
	}

	// 2. Verify Default Agent exists
	if _, err := s.agentRepo.GetByID(ctx, req.DefaultAgentID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("default agent not found")
		}
		return err
	}

	// 3. Create Model
	model := &manage.DeviceModel{
		Name:            req.Name,
		BrandID:         req.BrandID,
		Board:           req.Board,
		DefaultAgentID:  req.DefaultAgentID,
		ClientBenefitID: req.ClientBenefitID,
		ImageURLs:       manage.StringList(req.ImageURLs),
		Status:          true, // Default enabled
	}

	if err := s.repo.Create(ctx, model); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errors.New("device model name already exists")
		}
		return err
	}
	return nil
}

func (s *clientDeviceModelService) Update(ctx context.Context, clientID uint, id uint, req request.ClientDeviceModelUpdateRequest) error {
	// 1. Get Model & Verify Ownership (via Brand)
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return errors.New("device model not found")
	}

	brand, err := s.brandRepo.GetById(ctx, model.BrandID)
	if err != nil {
		return err
	}
	if brand.ClientID != clientID {
		return errors.New("permission denied: device model does not belong to client")
	}

	// 2. Update Fields
	if req.Name != "" {
		model.Name = req.Name
	}
	if req.Board != nil {
		model.Board = req.Board
	}
	if req.DefaultAgentID != "" {
		if _, err := s.agentRepo.GetByID(ctx, req.DefaultAgentID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("default agent not found")
			}
			return err
		}
		model.DefaultAgentID = req.DefaultAgentID
	}
	if req.ClientBenefitID > 0 {
		model.ClientBenefitID = req.ClientBenefitID
	}
	if req.ImageURLs != nil {
		model.ImageURLs = manage.StringList(*req.ImageURLs)
	}
	if req.Status != nil {
		model.Status = *req.Status
	}

	if err := s.repo.Update(ctx, model); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return errors.New("device model name already exists")
		}
		return err
	}
	return nil
}

func (s *clientDeviceModelService) Delete(ctx context.Context, clientID uint, id uint) error {
	// 1. Check Existence & Ownership
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return errors.New("device model not found")
	}
	brand, err := s.brandRepo.GetById(ctx, model.BrandID)
	if err != nil {
		return err
	}
	if brand.ClientID != clientID {
		return errors.New("permission denied: device model does not belong to client")
	}

	// 2. Integrity Check: Check if used by devices
	// Use List to get count (page size 1 is enough but current repo doesn't support limit 1 easily without page struct)
	// common.Page{Page: 1, PageSize: 1}
	_, count, err := s.deviceRepo.List(ctx, common.Page{Page: 1, PageSize: 1}, &id)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("cannot delete: device model is in use by devices")
	}

	// 3. Soft Delete
	return s.repo.SoftDelete(ctx, id)
}

func (s *clientDeviceModelService) Get(ctx context.Context, clientID uint, id uint) (*response.DeviceModelResponse, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errors.New("device model not found")
	}

	// Verify Ownership
	brand, err := s.brandRepo.GetById(ctx, model.BrandID)
	if err != nil {
		return nil, err
	}
	if brand.ClientID != clientID {
		return nil, errors.New("permission denied: device model does not belong to client")
	}

	return s.toResponse(model), nil
}

func (s *clientDeviceModelService) Search(ctx context.Context, clientID uint, req request.ClientDeviceModelSearchRequest) ([]response.DeviceModelResponse, int64, error) {
	// Use repo.Search which supports filtering by ClientID (via JOIN brands)
	list, total, err := s.repo.Search(ctx, 0, clientID, req.Q, req.ToModel())
	if err != nil {
		return nil, 0, err
	}
	return s.toResponseList(list), total, nil
}

func (s *clientDeviceModelService) ListByBrand(ctx context.Context, clientID uint, brandID uint, req request.ClientDeviceModelListByBrandRequest) ([]response.DeviceModelResponse, int64, error) {
	// 1. Verify Brand Ownership
	brand, err := s.brandRepo.GetById(ctx, brandID)
	if err != nil {
		return nil, 0, err
	}
	if brand.ClientID != clientID {
		return nil, 0, errors.New("permission denied: brand does not belong to client")
	}

	// 2. Search by BrandID (and ClientID redundant but safe)
	list, total, err := s.repo.Search(ctx, brandID, clientID, "", req.ToModel())
	if err != nil {
		return nil, 0, err
	}
	return s.toResponseList(list), total, nil
}

func (s *clientDeviceModelService) toResponse(model *manage.DeviceModel) *response.DeviceModelResponse {
	var agentName string
	if model.DefaultAgent.AgentName != nil {
		agentName = *model.DefaultAgent.AgentName
	}
	return &response.DeviceModelResponse{
		ID:                model.ID,
		Name:              model.Name,
		BrandID:           model.BrandID,
		BrandName:         model.Brand.BrandName,
		Board:             model.Board,
		Status:            model.Status,
		DefaultAgentID:    model.DefaultAgentID,
		DefaultAgentName:  agentName,
		ClientBenefitID:   model.ClientBenefitID,
		ClientBenefitName: model.ClientBenefit.BenefitName,
		ImageURLs:         []string(model.ImageURLs),
		BenefitExpireAt:   model.BenefitExpireAt,
		CreatedAt:         model.CreatedAt,
		UpdatedAt:         model.UpdatedAt,
	}
}

func (s *clientDeviceModelService) toResponseList(list []manage.DeviceModel) []response.DeviceModelResponse {
	resList := make([]response.DeviceModelResponse, 0, len(list))
	for _, model := range list {
		resList = append(resList, *s.toResponse(&model))
	}
	return resList
}
