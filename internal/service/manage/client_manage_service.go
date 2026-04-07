package manage

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
	svcReq "ASP/internal/service/DTO/request"
	svcResp "ASP/internal/service/DTO/response"
	"context"
	"strings"
)

type ClientManageService interface {
	// CreateClient 创建客户
	// 使用 DTO 作为输入，返回脱敏后的客户详情
	CreateClient(ctx context.Context, req svcReq.ClientCreateRequest) (*svcResp.ClientDetail, error)

	// UpdateClientName 更新客户名称（用户名）
	UpdateClientName(ctx context.Context, req svcReq.ClientUpdateNameRequest) error
	// UpdateClientEmail 更新客户邮箱
	UpdateClientEmail(ctx context.Context, req svcReq.ClientUpdateEmailRequest) error
	// UpdateClientPassword 更新客户密码（管理端重置，无需旧密码）
	UpdateClientPassword(ctx context.Context, req svcReq.ClientUpdatePasswordRequest) error

	// EnableClient 启用客户
	EnableClient(ctx context.Context, req svcReq.ClientIDRequest) error
	// DisableClient 禁用客户
	DisableClient(ctx context.Context, req svcReq.ClientIDRequest) error
	// DeleteClient 软删除客户
	DeleteClient(ctx context.Context, req svcReq.ClientIDRequest) error

	// GetClientByID 获取客户详情（脱敏）
	GetClientByID(ctx context.Context, id uint) (*svcResp.ClientDetail, error)
	// ListClients 分页列出客户（返回列表与总数）
	ListClients(ctx context.Context, page common.Page) ([]svcResp.ClientSummary, int64, error)
	// SearchClientsByName 按名称搜索客户（分页）
	SearchClientsByName(ctx context.Context, keyword string, page common.Page) ([]svcResp.ClientSummary, int64, error)

	// CreateBrand 为客户创建品牌
	CreateBrand(ctx context.Context, req svcReq.BrandCreateRequest) (*svcResp.BrandDetail, error)
	// UpdateBrandName 更新品牌名称
	UpdateBrandName(ctx context.Context, req svcReq.BrandUpdateNameRequest) error
	// UpdateBrandDescription 更新品牌描述
	UpdateBrandDescription(ctx context.Context, req svcReq.BrandUpdateDescriptionRequest) error
	// UpdateBrandIcon 更新品牌图标URL
	UpdateBrandIcon(ctx context.Context, req svcReq.BrandUpdateIconRequest) error
	// DeleteBrand 软删除品牌
	DeleteBrand(ctx context.Context, req svcReq.BrandIDRequest) error

	// GetBrandByID 获取品牌详情
	GetBrandByID(ctx context.Context, id uint) (*svcResp.BrandDetail, error)
	// ListBrandsByClient 分页列出客户下的品牌（返回列表与总数）
	ListBrandsByClient(ctx context.Context, clientID uint, page common.Page) ([]svcResp.BrandSummary, int64, error)
	// ListBrands 分页列出所有品牌
	ListBrands(ctx context.Context, page common.Page) ([]svcResp.BrandSummary, int64, error)
	// SearchBrandsByName 按名称搜索品牌
	SearchBrandsByName(ctx context.Context, keyword string, page common.Page) ([]svcResp.BrandSummary, int64, error)
}

type clientManageService struct {
	clientRepo  repo.ClientRepo
	benefitRepo repo.BenefitRepo
	brandRepo   repo.BrandRepo
}

func NewClientManageService(cr repo.ClientRepo, br repo.BenefitRepo, brand repo.BrandRepo) ClientManageService {
	return &clientManageService{clientRepo: cr, benefitRepo: br, brandRepo: brand}
}

func isValidEmail(s string) bool {
	if len(s) < 3 {
		return false
	}
	if !strings.Contains(s, "@") {
		return false
	}
	if !strings.Contains(s, ".") {
		return false
	}
	return true
}

func (s *clientManageService) CreateClient(ctx context.Context, req svcReq.ClientCreateRequest) (*svcResp.ClientDetail, error) {
	if req.ClientUsername == "" {
		return nil, ErrEmptyClientUsername
	}
	if req.ClientEmail == "" {
		return nil, ErrEmptyClientEmail
	}
	if !isValidEmail(req.ClientEmail) {
		return nil, ErrInvalidClientEmail
	}
	if req.PlainPassword == "" {
		return nil, ErrEmptyPassword
	}
	c := &manage.Client{
		ClientUsername: req.ClientUsername,
		ClientEmail:    req.ClientEmail,
		XiaozhiUserID:  req.XiaozhiUserID,
		Status:         1,
	}
	if err := c.SetPassword(req.PlainPassword); err != nil {
		return nil, err
	}
	if err := s.clientRepo.Create(ctx, c); err != nil {
		return nil, err
	}
	return &svcResp.ClientDetail{
		ID:             c.ID,
		ClientUsername: c.ClientUsername,
		ClientEmail:    c.ClientEmail,
		Status:         c.Status,
		XiaozhiUserID:  c.XiaozhiUserID,
		DeviceCount:    0,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}, nil
}

func (s *clientManageService) UpdateClientName(ctx context.Context, req svcReq.ClientUpdateNameRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.ClientUsername == "" {
		return ErrEmptyClientUsername
	}

	if c, err := s.clientRepo.GetByUsername(ctx, req.ClientUsername); err == nil && c.ID != req.ID {
		return ErrClientUsernameExists
	}

	return s.clientRepo.UpdateName(ctx, int64(req.ID), req.ClientUsername)
}

func (s *clientManageService) UpdateClientEmail(ctx context.Context, req svcReq.ClientUpdateEmailRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.ClientEmail == "" {
		return ErrEmptyClientEmail
	}
	if !isValidEmail(req.ClientEmail) {
		return ErrInvalidClientEmail
	}

	if c, err := s.clientRepo.GetByEmail(ctx, req.ClientEmail); err == nil && c.ID != req.ID {
		return ErrClientEmailExists
	}

	return s.clientRepo.UpdateEmail(ctx, int64(req.ID), req.ClientEmail)
}

func (s *clientManageService) UpdateClientPassword(ctx context.Context, req svcReq.ClientUpdatePasswordRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.NewPassword == "" {
		return ErrEmptyPassword
	}
	u := &manage.Client{}
	if err := u.SetPassword(req.NewPassword); err != nil {
		return err
	}
	return s.clientRepo.UpdatePassword(ctx, int64(req.ID), u.ClientPassword)
}

func (s *clientManageService) EnableClient(ctx context.Context, req svcReq.ClientIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	return s.clientRepo.Enable(ctx, int64(req.ID))
}

func (s *clientManageService) DisableClient(ctx context.Context, req svcReq.ClientIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	return s.clientRepo.Disable(ctx, int64(req.ID))
}

func (s *clientManageService) DeleteClient(ctx context.Context, req svcReq.ClientIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	return s.clientRepo.SoftDelete(ctx, int64(req.ID))
}

func (s *clientManageService) GetClientByID(ctx context.Context, id uint) (*svcResp.ClientDetail, error) {
	if id == 0 {
		return nil, ErrInvalidID
	}
	c, err := s.clientRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// var benefitName string
	// var benefitQuota int

	deviceCount, err := s.brandRepo.CountDevicesByClientID(ctx, c.ID)
	if err != nil {
		return nil, err
	}

	return &svcResp.ClientDetail{
		ID:             c.ID,
		ClientUsername: c.ClientUsername,
		ClientEmail:    c.ClientEmail,
		Status:         c.Status,
		XiaozhiUserID:  c.XiaozhiUserID,
		DeviceCount:    deviceCount,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}, nil
}

func (s *clientManageService) ListClients(ctx context.Context, page common.Page) ([]svcResp.ClientSummary, int64, error) {
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}
	list, total, err := s.clientRepo.List(ctx, page)
	if err != nil {
		return nil, 0, err
	}

	// Benefits loading removed

	out := make([]svcResp.ClientSummary, 0, len(list))
	for _, c := range list {
		// var benefitName string
		// var benefitQuota int

		deviceCount, err := s.brandRepo.CountDevicesByClientID(ctx, c.ID)
		if err != nil {
			return nil, 0, err
		}

		out = append(out, svcResp.ClientSummary{
			ID:             c.ID,
			ClientUsername: c.ClientUsername,
			ClientEmail:    c.ClientEmail,
			Status:         c.Status,
			DeviceCount:    deviceCount,
		})
	}
	return out, total, nil
}

func (s *clientManageService) SearchClientsByName(ctx context.Context, keyword string, page common.Page) ([]svcResp.ClientSummary, int64, error) {
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}
	if keyword == "" {
		return []svcResp.ClientSummary{}, 0, nil
	}
	list, total, err := s.clientRepo.SearchByUsername(ctx, keyword, page)
	if err != nil {
		return nil, 0, err
	}

	out := make([]svcResp.ClientSummary, 0, len(list))
	for _, c := range list {
		deviceCount, err := s.brandRepo.CountDevicesByClientID(ctx, c.ID)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, svcResp.ClientSummary{
			ID:             c.ID,
			ClientUsername: c.ClientUsername,
			ClientEmail:    c.ClientEmail,
			Status:         c.Status,
			DeviceCount:    deviceCount,
		})
	}
	return out, total, nil
}

func (s *clientManageService) CreateBrand(ctx context.Context, req svcReq.BrandCreateRequest) (*svcResp.BrandDetail, error) {
	if req.ClientID == 0 {
		return nil, ErrInvalidClientID
	}
	if _, err := s.clientRepo.GetByID(ctx, req.ClientID); err != nil {
		return nil, ErrClientNotFound
	}
	if req.BrandName == "" {
		return nil, ErrEmptyBrandName
	}
	b := &manage.Brand{
		ClientID:         req.ClientID,
		BrandName:        req.BrandName,
		BrandDescription: req.BrandDescription,
		IconURL:          req.IconURL,
	}
	if err := s.brandRepo.Create(ctx, b); err != nil {
		return nil, err
	}
	return &svcResp.BrandDetail{
		ID:               b.ID,
		ClientID:         b.ClientID,
		BrandName:        b.BrandName,
		BrandDescription: b.BrandDescription,
		IconURL:          b.IconURL,
		CreatedAt:        b.CreatedAt,
		UpdatedAt:        b.UpdatedAt,
	}, nil
}

func (s *clientManageService) UpdateBrandName(ctx context.Context, req svcReq.BrandUpdateNameRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BrandName == "" {
		return ErrEmptyBrandName
	}
	return s.brandRepo.UpdateName(ctx, req.ID, req.BrandName)
}

func (s *clientManageService) UpdateBrandDescription(ctx context.Context, req svcReq.BrandUpdateDescriptionRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	return s.brandRepo.UpdateDescription(ctx, req.ID, req.BrandDescription)
}

func (s *clientManageService) UpdateBrandIcon(ctx context.Context, req svcReq.BrandUpdateIconRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	return s.brandRepo.UpdateIconURL(ctx, req.ID, req.IconURL)
}

func (s *clientManageService) DeleteBrand(ctx context.Context, req svcReq.BrandIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	return s.brandRepo.SoftDelete(ctx, req.ID)
}

func (s *clientManageService) GetBrandByID(ctx context.Context, id uint) (*svcResp.BrandDetail, error) {
	if id == 0 {
		return nil, ErrInvalidID
	}
	b, err := s.brandRepo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	return &svcResp.BrandDetail{
		ID:               b.ID,
		ClientID:         b.ClientID,
		BrandName:        b.BrandName,
		BrandDescription: b.BrandDescription,
		IconURL:          b.IconURL,
		CreatedAt:        b.CreatedAt,
		UpdatedAt:        b.UpdatedAt,
	}, nil
}

func (s *clientManageService) ListBrandsByClient(ctx context.Context, clientID uint, page common.Page) ([]svcResp.BrandSummary, int64, error) {
	if clientID == 0 {
		return nil, 0, ErrInvalidClientID
	}
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}
	list, total, err := s.brandRepo.ListByClientID(ctx, clientID, page)
	if err != nil {
		return nil, 0, err
	}
	out := make([]svcResp.BrandSummary, 0, len(list))
	for _, b := range list {
		out = append(out, svcResp.BrandSummary{
			ID:               b.ID,
			ClientID:         b.ClientID,
			BrandName:        b.BrandName,
			BrandDescription: b.BrandDescription,
			IconURL:          b.IconURL,
		})
	}
	return out, total, nil
}

func (s *clientManageService) ListBrands(ctx context.Context, page common.Page) ([]svcResp.BrandSummary, int64, error) {
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}
	list, total, err := s.brandRepo.List(ctx, page)
	if err != nil {
		return nil, 0, err
	}
	out := make([]svcResp.BrandSummary, 0, len(list))
	for _, b := range list {
		out = append(out, svcResp.BrandSummary{
			ID:               b.ID,
			ClientID:         b.ClientID,
			BrandName:        b.BrandName,
			BrandDescription: b.BrandDescription,
			IconURL:          b.IconURL,
		})
	}
	return out, total, nil
}

func (s *clientManageService) SearchBrandsByName(ctx context.Context, keyword string, page common.Page) ([]svcResp.BrandSummary, int64, error) {
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}
	if keyword == "" {
		return []svcResp.BrandSummary{}, 0, nil
	}
	list, total, err := s.brandRepo.Search(ctx, keyword, page)
	if err != nil {
		return nil, 0, err
	}
	out := make([]svcResp.BrandSummary, 0, len(list))
	for _, b := range list {
		out = append(out, svcResp.BrandSummary{
			ID:               b.ID,
			ClientID:         b.ClientID,
			BrandName:        b.BrandName,
			BrandDescription: b.BrandDescription,
			IconURL:          b.IconURL,
		})
	}
	return out, total, nil
}
