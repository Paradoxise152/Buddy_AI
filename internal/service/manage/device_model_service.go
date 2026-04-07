package manage

import (
	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type DeviceModelService interface {
	Create(ctx context.Context, req request.DeviceModelCreateRequest) (*manage.DeviceModel, error)
	Update(ctx context.Context, id uint, req request.DeviceModelUpdateRequest) error
	Delete(ctx context.Context, id uint) error
	Get(ctx context.Context, id uint) (*response.DeviceModelResponse, error)
	Search(ctx context.Context, req request.DeviceModelSearchRequest) ([]response.DeviceModelResponse, int64, error)
	ListByBrand(ctx context.Context, req request.DeviceModelListByBrandRequest) ([]response.DeviceModelResponse, int64, error)
	ListByClient(ctx context.Context, req request.DeviceModelListByClientRequest) ([]response.DeviceModelResponse, int64, error)
}

type deviceModelService struct {
	repo repo.DeviceModelRepo
}

func NewDeviceModelService(repo repo.DeviceModelRepo) DeviceModelService {
	return &deviceModelService{repo: repo}
}

func (s *deviceModelService) Create(ctx context.Context, req request.DeviceModelCreateRequest) (*manage.DeviceModel, error) {
	if req.Name == "" {
		return nil, ErrEmptyDeviceModelName
	}

	model := &manage.DeviceModel{
		Name:            req.Name,
		BrandID:         req.BrandID,
		Board:           req.Board,
		DefaultAgentID:  req.DefaultAgentID,
		ClientBenefitID: req.ClientBenefitID,
		ImageURLs:       manage.StringList(req.ImageURLs),
		BenefitExpireAt: time.Now().AddDate(0, 0, req.Duration),
		Status:          true, // Default enable
	}

	if err := s.repo.Create(ctx, model); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, ErrDeviceModelNameExists
		}
		return nil, err
	}
	return model, nil
}

func (s *deviceModelService) Update(ctx context.Context, id uint, req request.DeviceModelUpdateRequest) error {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrDeviceModelNotFound
	}

	if req.Name != "" {
		model.Name = req.Name
	}
	if req.BrandID > 0 {
		model.BrandID = req.BrandID
	}
	if req.Board != nil {
		model.Board = req.Board
	}
	if req.DefaultAgentID != "" {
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
			return ErrDeviceModelNameExists
		}
		return err
	}
	return nil
}

func (s *deviceModelService) Delete(ctx context.Context, id uint) error {
	// Check existence
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return ErrDeviceModelNotFound
	}
	return s.repo.SoftDelete(ctx, id)
}

func (s *deviceModelService) Get(ctx context.Context, id uint) (*response.DeviceModelResponse, error) {
	model, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, ErrDeviceModelNotFound
	}

	res := &response.DeviceModelResponse{
		ID:                model.ID,
		Name:              model.Name,
		BrandID:           model.BrandID,
		BrandName:         model.Brand.BrandName,
		Board:             model.Board,
		Status:            model.Status,
		DefaultAgentID:    model.DefaultAgentID,
		ClientBenefitID:   model.ClientBenefitID,
		ClientBenefitName: model.ClientBenefit.BenefitName,
		ImageURLs:         []string(model.ImageURLs),
		BenefitExpireAt:   model.BenefitExpireAt,
		CreatedAt:         model.CreatedAt,
		UpdatedAt:         model.UpdatedAt,
	}
	return res, nil
}

func (s *deviceModelService) Search(ctx context.Context, req request.DeviceModelSearchRequest) ([]response.DeviceModelResponse, int64, error) {
	list, total, err := s.repo.Search(ctx, req.BrandID, req.ClientID, req.Q, req.ToModel())
	if err != nil {
		return nil, 0, err
	}

	return s.toResponseList(list), total, nil
}

func (s *deviceModelService) ListByBrand(ctx context.Context, req request.DeviceModelListByBrandRequest) ([]response.DeviceModelResponse, int64, error) {
	list, total, err := s.repo.Search(ctx, req.BrandID, 0, req.Q, req.ToModel())
	if err != nil {
		return nil, 0, err
	}
	return s.toResponseList(list), total, nil
}

func (s *deviceModelService) ListByClient(ctx context.Context, req request.DeviceModelListByClientRequest) ([]response.DeviceModelResponse, int64, error) {
	list, total, err := s.repo.Search(ctx, 0, req.ClientID, req.Q, req.ToModel())
	if err != nil {
		return nil, 0, err
	}
	return s.toResponseList(list), total, nil
}

func (s *deviceModelService) toResponseList(list []manage.DeviceModel) []response.DeviceModelResponse {
	resList := make([]response.DeviceModelResponse, 0, len(list))
	for _, model := range list {
		resList = append(resList, response.DeviceModelResponse{
			ID:                model.ID,
			Name:              model.Name,
			BrandID:           model.BrandID,
			BrandName:         model.Brand.BrandName,
			Board:             model.Board,
			Status:            model.Status,
			DefaultAgentID:    model.DefaultAgentID,
			ClientBenefitID:   model.ClientBenefitID,
			ClientBenefitName: model.ClientBenefit.BenefitName,
			ImageURLs:         []string(model.ImageURLs),
			BenefitExpireAt:   model.BenefitExpireAt,
			CreatedAt:         model.CreatedAt,
			UpdatedAt:         model.UpdatedAt,
		})
	}
	return resList
}
