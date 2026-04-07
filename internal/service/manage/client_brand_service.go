package manage

import (
	"context"
	"errors"

	"ASP/internal/api/v1/DTO/request"
	"ASP/internal/api/v1/DTO/response"
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
)

type ClientBrandService interface {
	CreateBrand(ctx context.Context, clientID uint, req request.ClientBrandCreateRequest) error
	DeleteBrand(ctx context.Context, clientID uint, brandID uint) error
	ListBrands(ctx context.Context, clientID uint, page common.Page) ([]response.ClientBrandResponse, int64, error)
	SearchBrands(ctx context.Context, clientID uint, keyword string, page common.Page) ([]response.ClientBrandResponse, int64, error)
	GetBrand(ctx context.Context, clientID uint, brandID uint) (*response.ClientBrandResponse, error)
	UpdateBrand(ctx context.Context, clientID uint, brandID uint, req request.ClientBrandUpdateRequest) error
}

type clientBrandService struct {
	brandRepo repo.BrandRepo
}

func NewClientBrandService(brandRepo repo.BrandRepo) ClientBrandService {
	return &clientBrandService{brandRepo: brandRepo}
}

func (s *clientBrandService) CreateBrand(ctx context.Context, clientID uint, req request.ClientBrandCreateRequest) error {
	brand := &manage.Brand{
		ClientID:         clientID,
		BrandName:        req.BrandName,
		BrandDescription: req.BrandDescription,
		IconURL:          req.IconURL,
	}
	return s.brandRepo.Create(ctx, brand)
}

func (s *clientBrandService) DeleteBrand(ctx context.Context, clientID uint, brandID uint) error {
	// Verify ownership
	brand, err := s.brandRepo.GetById(ctx, brandID)
	if err != nil {
		return err
	}
	if brand.ClientID != clientID {
		return errors.New("permission denied: brand does not belong to client")
	}
	return s.brandRepo.SoftDelete(ctx, brandID)
}

func (s *clientBrandService) ListBrands(ctx context.Context, clientID uint, page common.Page) ([]response.ClientBrandResponse, int64, error) {
	brands, total, err := s.brandRepo.ListByClientID(ctx, clientID, page)
	if err != nil {
		return nil, 0, err
	}

	var resp []response.ClientBrandResponse
	for _, b := range brands {
		dtCount, err := s.brandRepo.CountDeviceModelsByBrandID(ctx, b.ID)
		if err != nil {
			return nil, 0, err
		}
		dCount, err := s.brandRepo.CountDevicesByBrandID(ctx, b.ID)
		if err != nil {
			return nil, 0, err
		}

		resp = append(resp, response.ClientBrandResponse{
			ID:               b.ID,
			BrandName:        b.BrandName,
			BrandDescription: b.BrandDescription,
			IconURL:          b.IconURL,
			DeviceTypeCount:  dtCount,
			DeviceCount:      dCount,
			CreatedAt:        b.CreatedAt,
		})
	}
	return resp, total, nil
}

func (s *clientBrandService) SearchBrands(ctx context.Context, clientID uint, keyword string, page common.Page) ([]response.ClientBrandResponse, int64, error) {
	brands, total, err := s.brandRepo.SearchByClientID(ctx, clientID, keyword, page)
	if err != nil {
		return nil, 0, err
	}

	var resp []response.ClientBrandResponse
	for _, b := range brands {
		dtCount, err := s.brandRepo.CountDeviceModelsByBrandID(ctx, b.ID)
		if err != nil {
			return nil, 0, err
		}
		dCount, err := s.brandRepo.CountDevicesByBrandID(ctx, b.ID)
		if err != nil {
			return nil, 0, err
		}

		resp = append(resp, response.ClientBrandResponse{
			ID:               b.ID,
			BrandName:        b.BrandName,
			BrandDescription: b.BrandDescription,
			IconURL:          b.IconURL,
			DeviceTypeCount:  dtCount,
			DeviceCount:      dCount,
			CreatedAt:        b.CreatedAt,
		})
	}
	return resp, total, nil
}

func (s *clientBrandService) GetBrand(ctx context.Context, clientID uint, brandID uint) (*response.ClientBrandResponse, error) {
	brand, err := s.brandRepo.GetById(ctx, brandID)
	if err != nil {
		return nil, err
	}
	if brand.ClientID != clientID {
		return nil, errors.New("permission denied: brand does not belong to client")
	}

	dtCount, err := s.brandRepo.CountDeviceModelsByBrandID(ctx, brand.ID)
	if err != nil {
		return nil, err
	}
	dCount, err := s.brandRepo.CountDevicesByBrandID(ctx, brand.ID)
	if err != nil {
		return nil, err
	}

	return &response.ClientBrandResponse{
		ID:               brand.ID,
		BrandName:        brand.BrandName,
		BrandDescription: brand.BrandDescription,
		IconURL:          brand.IconURL,
		DeviceTypeCount:  dtCount,
		DeviceCount:      dCount,
		CreatedAt:        brand.CreatedAt,
	}, nil
}

func (s *clientBrandService) UpdateBrand(ctx context.Context, clientID uint, brandID uint, req request.ClientBrandUpdateRequest) error {
	brand, err := s.brandRepo.GetById(ctx, brandID)
	if err != nil {
		return err
	}
	if brand.ClientID != clientID {
		return errors.New("permission denied: brand does not belong to client")
	}

	if req.BrandName != "" {
		if err := s.brandRepo.UpdateName(ctx, brandID, req.BrandName); err != nil {
			return err
		}
	}
	if req.BrandDescription != "" {
		if err := s.brandRepo.UpdateDescription(ctx, brandID, req.BrandDescription); err != nil {
			return err
		}
	}
	if req.IconURL != "" {
		if err := s.brandRepo.UpdateIconURL(ctx, brandID, req.IconURL); err != nil {
			return err
		}
	}
	return nil
}
