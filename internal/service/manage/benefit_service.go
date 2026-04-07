package manage

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	"ASP/internal/repo"
	svcReq "ASP/internal/service/DTO/request"
	svcResp "ASP/internal/service/DTO/response"
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
)

// BenefitService 用于管理客户权益与用户权益
// - 客户权益（ClientBenefit）：平台面向客户（租户）的套餐模板
// - 用户权益（UserBenefit）：平台面向终端用户的可购买套餐
type BenefitService interface {
	// CreateClientBenefit 创建客户权益模板
	CreateClientBenefit(ctx context.Context, req svcReq.ClientBenefitCreateRequest) (*svcResp.ClientBenefitDetail, error)
	// UpdateClientBenefitName 更新客户权益名称
	UpdateClientBenefitName(ctx context.Context, req svcReq.ClientBenefitUpdateNameRequest) error
	// UpdateClientBenefitDescription 更新客户权益描述
	UpdateClientBenefitDescription(ctx context.Context, req svcReq.ClientBenefitUpdateDescriptionRequest) error
	// UpdateClientBenefitQuota 更新客户权益每日配额
	UpdateClientBenefitQuota(ctx context.Context, req svcReq.ClientBenefitUpdateQuotaRequest) error
	// UpdateClientBenefitPrice 更新客户权益价格（分）
	UpdateClientBenefitPrice(ctx context.Context, req svcReq.ClientBenefitUpdatePriceRequest) error
	// EnableClientBenefit 启用客户权益
	EnableClientBenefit(ctx context.Context, req svcReq.ClientBenefitIDRequest) error
	// DisableClientBenefit 禁用客户权益
	DisableClientBenefit(ctx context.Context, req svcReq.ClientBenefitIDRequest) error
	// DeleteClientBenefit 软删除客户权益
	DeleteClientBenefit(ctx context.Context, req svcReq.ClientBenefitIDRequest) error
	// GetClientBenefitByID 获取客户权益详情
	GetClientBenefitByID(ctx context.Context, id uint) (*svcResp.ClientBenefitDetail, error)
	// ListClientBenefits 分页列出客户权益（列表与总数）
	ListClientBenefits(ctx context.Context, page common.Page) ([]svcResp.ClientBenefitSummary, int64, error)

	// CreateUserBenefit 创建用户权益模板
	CreateUserBenefit(ctx context.Context, req svcReq.UserBenefitCreateRequest) (*svcResp.UserBenefitDetail, error)
	// UpdateUserBenefitName 更新用户权益名称
	UpdateUserBenefitName(ctx context.Context, req svcReq.UserBenefitUpdateNameRequest) error
	// UpdateUserBenefitDescription 更新用户权益描述
	UpdateUserBenefitDescription(ctx context.Context, req svcReq.UserBenefitUpdateDescriptionRequest) error
	// UpdateUserBenefitValidDays 更新用户权益时长（天）
	UpdateUserBenefitValidDays(ctx context.Context, req svcReq.UserBenefitUpdateValidDaysRequest) error
	// UpdateUserBenefitQuota 更新用户权益每日配额
	UpdateUserBenefitQuota(ctx context.Context, req svcReq.UserBenefitUpdateQuotaRequest) error
	// UpdateUserBenefitPrice 更新用户权益价格（分）
	UpdateUserBenefitPrice(ctx context.Context, req svcReq.UserBenefitUpdatePriceRequest) error
	// EnableUserBenefit 启用用户权益
	EnableUserBenefit(ctx context.Context, req svcReq.UserBenefitIDRequest) error
	// DisableUserBenefit 禁用用户权益
	DisableUserBenefit(ctx context.Context, req svcReq.UserBenefitIDRequest) error
	// DeleteUserBenefit 软删除用户权益
	DeleteUserBenefit(ctx context.Context, req svcReq.UserBenefitIDRequest) error
	// GetUserBenefitByID 获取用户权益详情
	GetUserBenefitByID(ctx context.Context, id uint) (*svcResp.UserBenefitDetail, error)
	// ListUserBenefits 分页列出用户权益（列表与总数）
	ListUserBenefits(ctx context.Context, page common.Page) ([]svcResp.UserBenefitSummary, int64, error)
	// CheckDeviceModelBenefitValidity 检查设备类型的权益是否有效
	CheckDeviceModelBenefitValidity(ctx context.Context, req svcReq.DeviceModelBenefitCheckRequest) (*svcResp.DeviceModelBenefitStatus, error)
	// RechargeDeviceModelBenefit 为设备类型充值权益
	RechargeDeviceModelBenefit(ctx context.Context, req svcReq.DeviceModelRechargeRequest) (*svcResp.RechargeRecordSummary, error)
	// ListRechargeRecords 分页查询设备类型的充值记录
	ListRechargeRecords(ctx context.Context, deviceModelID uint, page common.Page) ([]svcResp.RechargeRecordSummary, int64, error)
}

type benefitService struct {
	benefitRepo        repo.BenefitRepo
	deviceModelRepo    repo.DeviceModelRepo
	rechargeRecordRepo repo.RechargeRecordRepo
}

func NewBenefitService(br repo.BenefitRepo, dmr repo.DeviceModelRepo, rrr repo.RechargeRecordRepo) BenefitService {
	return &benefitService{
		benefitRepo:        br,
		deviceModelRepo:    dmr,
		rechargeRecordRepo: rrr,
	}
}

func (s *benefitService) CreateClientBenefit(ctx context.Context, req svcReq.ClientBenefitCreateRequest) (*svcResp.ClientBenefitDetail, error) {
	if req.BenefitName == "" {
		return nil, ErrEmptyBenefitName
	}
	if req.BenefitQuota <= 0 {
		return nil, ErrInvalidBenefitQuota
	}
	if req.BenefitPrice < 0 {
		return nil, ErrInvalidBenefitPrice
	}
	b := &manage.ClientBenefit{
		BenefitName:        req.BenefitName,
		BenefitDescription: req.BenefitDescription,
		BenefitQuota:       req.BenefitQuota,
		BenefitPrice:       req.BenefitPrice,
		Enabled:            req.Enabled,
	}
	if err := s.benefitRepo.CreateClientBenefit(ctx, b); err != nil {
		return nil, mapClientBenefitError(err)
	}
	return &svcResp.ClientBenefitDetail{
		ID:                 b.ID,
		BenefitName:        b.BenefitName,
		BenefitDescription: b.BenefitDescription,
		BenefitQuota:       b.BenefitQuota,
		BenefitPrice:       b.BenefitPrice,
		Enabled:            b.Enabled,
		CreatedAt:          b.CreatedAt,
		UpdatedAt:          b.UpdatedAt,
	}, nil
}

func (s *benefitService) ensureClientBenefitExists(ctx context.Context, id uint) error {
	if id == 0 {
		return ErrInvalidID
	}
	if _, err := s.benefitRepo.GetClientBenefitByID(ctx, int64(id)); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateClientBenefitName(ctx context.Context, req svcReq.ClientBenefitUpdateNameRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BenefitName == "" {
		return ErrEmptyBenefitName
	}
	if err := s.ensureClientBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateClientBenefitName(ctx, int64(req.ID), req.BenefitName); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateClientBenefitDescription(ctx context.Context, req svcReq.ClientBenefitUpdateDescriptionRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureClientBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateClientBenefitDescription(ctx, int64(req.ID), req.BenefitDescription); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateClientBenefitQuota(ctx context.Context, req svcReq.ClientBenefitUpdateQuotaRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BenefitQuota <= 0 {
		return ErrInvalidBenefitQuota
	}
	if err := s.ensureClientBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateClientBenefitQuota(ctx, int64(req.ID), req.BenefitQuota); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateClientBenefitPrice(ctx context.Context, req svcReq.ClientBenefitUpdatePriceRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BenefitPrice < 0 {
		return ErrInvalidBenefitPrice
	}
	if err := s.ensureClientBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateClientBenefitPrice(ctx, int64(req.ID), req.BenefitPrice); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) EnableClientBenefit(ctx context.Context, req svcReq.ClientBenefitIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureClientBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.EnableClientBenefit(ctx, int64(req.ID)); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) DisableClientBenefit(ctx context.Context, req svcReq.ClientBenefitIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureClientBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.DisableClientBenefit(ctx, int64(req.ID)); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) DeleteClientBenefit(ctx context.Context, req svcReq.ClientBenefitIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureClientBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.SoftDeleteClientBenefit(ctx, int64(req.ID)); err != nil {
		return mapClientBenefitError(err)
	}
	return nil
}

func (s *benefitService) GetClientBenefitByID(ctx context.Context, id uint) (*svcResp.ClientBenefitDetail, error) {
	if id == 0 {
		return nil, ErrInvalidID
	}
	b, err := s.benefitRepo.GetClientBenefitByID(ctx, int64(id))
	if err != nil {
		return nil, mapClientBenefitError(err)
	}
	return &svcResp.ClientBenefitDetail{
		ID:                 b.ID,
		BenefitName:        b.BenefitName,
		BenefitDescription: b.BenefitDescription,
		BenefitQuota:       b.BenefitQuota,
		BenefitPrice:       b.BenefitPrice,
		Enabled:            b.Enabled,
		CreatedAt:          b.CreatedAt,
		UpdatedAt:          b.UpdatedAt,
	}, nil
}

func (s *benefitService) ListClientBenefits(ctx context.Context, page common.Page) ([]svcResp.ClientBenefitSummary, int64, error) {
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}
	list, err := s.benefitRepo.ListClientBenefits(ctx)
	if err != nil {
		return nil, 0, mapClientBenefitError(err)
	}
	total := int64(len(list))
	start := page.GetOffset()
	limit := page.GetLimit()
	if start > len(list) {
		start = len(list)
	}
	end := start + limit
	if end > len(list) {
		end = len(list)
	}
	sliced := list[start:end]
	out := make([]svcResp.ClientBenefitSummary, 0, len(sliced))
	for _, b := range sliced {
		out = append(out, svcResp.ClientBenefitSummary{
			ID:                 b.ID,
			BenefitName:        b.BenefitName,
			BenefitDescription: b.BenefitDescription,
			BenefitQuota:       b.BenefitQuota,
			BenefitPrice:       b.BenefitPrice,
			Enabled:            b.Enabled,
		})
	}
	return out, total, nil
}

func (s *benefitService) CreateUserBenefit(ctx context.Context, req svcReq.UserBenefitCreateRequest) (*svcResp.UserBenefitDetail, error) {
	if req.BenefitName == "" {
		return nil, ErrEmptyBenefitName
	}
	if req.BenefitValidDays <= 0 {
		return nil, ErrInvalidBenefitValidDays
	}
	if req.BenefitQuota <= 0 {
		return nil, ErrInvalidBenefitQuota
	}
	if req.BenefitPrice < 0 {
		return nil, ErrInvalidBenefitPrice
	}
	b := &manage.UserBenefit{
		BenefitName:        req.BenefitName,
		BenefitDescription: req.BenefitDescription,
		BenefitValidDays:   req.BenefitValidDays,
		BenefitQuota:       req.BenefitQuota,
		BenefitPrice:       req.BenefitPrice,
		Enabled:            req.Enabled,
	}
	if err := s.benefitRepo.CreateUserBenefit(ctx, b); err != nil {
		return nil, mapUserBenefitError(err)
	}
	return &svcResp.UserBenefitDetail{
		ID:                 b.ID,
		BenefitName:        b.BenefitName,
		BenefitDescription: b.BenefitDescription,
		BenefitValidDays:   b.BenefitValidDays,
		BenefitQuota:       b.BenefitQuota,
		BenefitPrice:       b.BenefitPrice,
		Enabled:            b.Enabled,
		CreatedAt:          b.CreatedAt,
		UpdatedAt:          b.UpdatedAt,
	}, nil
}

func (s *benefitService) ensureUserBenefitExists(ctx context.Context, id uint) error {
	if id == 0 {
		return ErrInvalidID
	}
	if _, err := s.benefitRepo.GetUserBenefitByID(ctx, int64(id)); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateUserBenefitName(ctx context.Context, req svcReq.UserBenefitUpdateNameRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BenefitName == "" {
		return ErrEmptyBenefitName
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateUserBenefitName(ctx, int64(req.ID), req.BenefitName); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateUserBenefitDescription(ctx context.Context, req svcReq.UserBenefitUpdateDescriptionRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateUserBenefitDescription(ctx, int64(req.ID), req.BenefitDescription); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateUserBenefitValidDays(ctx context.Context, req svcReq.UserBenefitUpdateValidDaysRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BenefitValidDays <= 0 {
		return ErrInvalidBenefitValidDays
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateUserBenefitValidDays(ctx, int64(req.ID), req.BenefitValidDays); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateUserBenefitQuota(ctx context.Context, req svcReq.UserBenefitUpdateQuotaRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BenefitQuota <= 0 {
		return ErrInvalidBenefitQuota
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateUserBenefitQuota(ctx, int64(req.ID), req.BenefitQuota); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) UpdateUserBenefitPrice(ctx context.Context, req svcReq.UserBenefitUpdatePriceRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if req.BenefitPrice < 0 {
		return ErrInvalidBenefitPrice
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.UpdateUserBenefitPrice(ctx, int64(req.ID), req.BenefitPrice); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) EnableUserBenefit(ctx context.Context, req svcReq.UserBenefitIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.EnableUserBenefit(ctx, int64(req.ID)); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) DisableUserBenefit(ctx context.Context, req svcReq.UserBenefitIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.DisableUserBenefit(ctx, int64(req.ID)); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) DeleteUserBenefit(ctx context.Context, req svcReq.UserBenefitIDRequest) error {
	if req.ID == 0 {
		return ErrInvalidID
	}
	if err := s.ensureUserBenefitExists(ctx, req.ID); err != nil {
		return err
	}
	if err := s.benefitRepo.SoftDeleteUserBenefit(ctx, int64(req.ID)); err != nil {
		return mapUserBenefitError(err)
	}
	return nil
}

func (s *benefitService) GetUserBenefitByID(ctx context.Context, id uint) (*svcResp.UserBenefitDetail, error) {
	if id == 0 {
		return nil, ErrInvalidID
	}
	b, err := s.benefitRepo.GetUserBenefitByID(ctx, int64(id))
	if err != nil {
		return nil, mapUserBenefitError(err)
	}
	return &svcResp.UserBenefitDetail{
		ID:                 b.ID,
		BenefitName:        b.BenefitName,
		BenefitDescription: b.BenefitDescription,
		BenefitValidDays:   b.BenefitValidDays,
		BenefitQuota:       b.BenefitQuota,
		BenefitPrice:       b.BenefitPrice,
		Enabled:            b.Enabled,
		CreatedAt:          b.CreatedAt,
		UpdatedAt:          b.UpdatedAt,
	}, nil
}

func (s *benefitService) ListUserBenefits(ctx context.Context, page common.Page) ([]svcResp.UserBenefitSummary, int64, error) {
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}
	list, err := s.benefitRepo.ListUserBenefits(ctx)
	if err != nil {
		return nil, 0, mapUserBenefitError(err)
	}
	total := int64(len(list))
	start := page.GetOffset()
	limit := page.GetLimit()
	if start > len(list) {
		start = len(list)
	}
	end := start + limit
	if end > len(list) {
		end = len(list)
	}
	sliced := list[start:end]
	out := make([]svcResp.UserBenefitSummary, 0, len(sliced))
	for _, b := range sliced {
		out = append(out, svcResp.UserBenefitSummary{
			ID:                 b.ID,
			BenefitName:        b.BenefitName,
			BenefitDescription: b.BenefitDescription,
			BenefitValidDays:   b.BenefitValidDays,
			BenefitQuota:       b.BenefitQuota,
			BenefitPrice:       b.BenefitPrice,
			Enabled:            b.Enabled,
		})
	}
	return out, total, nil
}

func isPermissionError(err error) bool {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "permission") {
		return true
	}
	if strings.Contains(msg, "denied") {
		return true
	}
	if strings.Contains(msg, "forbidden") {
		return true
	}
	return false
}

func mapClientBenefitError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrClientBenefitNotFound
	}
	if isPermissionError(err) {
		return ErrPermissionDenied
	}
	return ErrDatabaseError
}

func mapUserBenefitError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserBenefitNotFound
	}
	if isPermissionError(err) {
		return ErrPermissionDenied
	}
	return ErrDatabaseError
}

func (s *benefitService) CheckDeviceModelBenefitValidity(ctx context.Context, req svcReq.DeviceModelBenefitCheckRequest) (*svcResp.DeviceModelBenefitStatus, error) {
	if req.DeviceModelID == 0 {
		return nil, ErrInvalidID
	}
	dm, err := s.deviceModelRepo.GetByID(ctx, req.DeviceModelID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrClientBenefitNotFound
		}
		return nil, ErrDatabaseError
	}

	isValid := false
	if dm.BenefitExpireAt.After(time.Now()) {
		isValid = true
	}

	return &svcResp.DeviceModelBenefitStatus{
		DeviceModelID:   dm.ID,
		Valid:           isValid,
		BenefitExpireAt: dm.BenefitExpireAt,
		ClientBenefitID: dm.ClientBenefitID,
	}, nil
}

func (s *benefitService) RechargeDeviceModelBenefit(ctx context.Context, req svcReq.DeviceModelRechargeRequest) (*svcResp.RechargeRecordSummary, error) {
	if req.DeviceModelID == 0 {
		return nil, ErrInvalidID
	}
	if req.ClientBenefitID == 0 {
		return nil, ErrInvalidBenefitID
	}
	if req.Amount < 0 {
		return nil, ErrInvalidBenefitPrice
	}
	if req.DurationDays <= 0 {
		return nil, ErrInvalidBenefitValidDays
	}

	dm, err := s.deviceModelRepo.GetByID(ctx, req.DeviceModelID)
	if err != nil {
		return nil, ErrDatabaseError
	}

	// Validate the provided benefit exists
	benefit, err := s.benefitRepo.GetClientBenefitByID(ctx, int64(req.ClientBenefitID))
	if err != nil {
		return nil, ErrClientBenefitNotFound
	}

	record := &manage.RechargeRecord{
		DeviceModelID:   req.DeviceModelID,
		ClientBenefitID: req.ClientBenefitID,
		Amount:          req.Amount,
		DurationDays:    req.DurationDays,
		TransactionID:   req.TransactionID,
		OperatorID:      req.OperatorID,
		Remark:          req.Remark,
	}

	if err := s.rechargeRecordRepo.Create(ctx, record); err != nil {
		return nil, ErrDatabaseError
	}

	newExpireAt := time.Now()
	// If currently valid, add to existing time
	if dm.BenefitExpireAt.After(time.Now()) {
		newExpireAt = dm.BenefitExpireAt
	}

	newExpireAt = newExpireAt.AddDate(0, 0, req.DurationDays)
	dm.BenefitExpireAt = newExpireAt
	// Update device's current benefit binding
	dm.ClientBenefitID = req.ClientBenefitID

	if err := s.deviceModelRepo.Update(ctx, dm); err != nil {
		return nil, ErrDatabaseError
	}

	return &svcResp.RechargeRecordSummary{
		ID:              record.ID,
		DeviceModelID:   record.DeviceModelID,
		ClientBenefitID: record.ClientBenefitID,
		BenefitName:     benefit.BenefitName,
		Amount:          record.Amount,
		DurationDays:    record.DurationDays,
		TransactionID:   record.TransactionID,
		OperatorID:      record.OperatorID,
		Remark:          record.Remark,
		CreatedAt:       record.CreatedAt,
	}, nil
}

func (s *benefitService) ListRechargeRecords(ctx context.Context, deviceModelID uint, page common.Page) ([]svcResp.RechargeRecordSummary, int64, error) {
	if deviceModelID == 0 {
		return nil, 0, ErrInvalidID
	}
	if page.Page < 0 || page.PageSize < 0 {
		return nil, 0, ErrInvalidPageParam
	}

	list, total, err := s.rechargeRecordRepo.ListByDeviceModelID(ctx, deviceModelID, page)
	if err != nil {
		return nil, 0, ErrDatabaseError
	}

	out := make([]svcResp.RechargeRecordSummary, 0, len(list))
	for _, r := range list {
		out = append(out, svcResp.RechargeRecordSummary{
			ID:              r.ID,
			DeviceModelID:   r.DeviceModelID,
			ClientBenefitID: r.ClientBenefitID,
			BenefitName:     r.ClientBenefit.BenefitName,
			Amount:          r.Amount,
			DurationDays:    r.DurationDays,
			TransactionID:   r.TransactionID,
			OperatorID:      r.OperatorID,
			Remark:          r.Remark,
			CreatedAt:       r.CreatedAt,
		})
	}
	return out, total, nil
}
