package manage_test

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	svcReq "ASP/internal/service/DTO/request"
	svc "ASP/internal/service/manage"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// MockBenefitRepo implements repo.BenefitRepo
type MockBenefitRepo struct {
	mock.Mock
}

// Client Benefit Methods
func (m *MockBenefitRepo) CreateClientBenefit(ctx context.Context, benefit *manage.ClientBenefit) error {
	args := m.Called(ctx, benefit)
	return args.Error(0)
}
func (m *MockBenefitRepo) GetClientBenefitByID(ctx context.Context, id int64) (*manage.ClientBenefit, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*manage.ClientBenefit), args.Error(1)
}
func (m *MockBenefitRepo) ListClientBenefits(ctx context.Context) ([]*manage.ClientBenefit, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*manage.ClientBenefit), args.Error(1)
}
func (m *MockBenefitRepo) EnableClientBenefit(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockBenefitRepo) DisableClientBenefit(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateClientBenefitName(ctx context.Context, id int64, name string) error {
	args := m.Called(ctx, id, name)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateClientBenefitDescription(ctx context.Context, id int64, description string) error {
	args := m.Called(ctx, id, description)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateClientBenefitQuota(ctx context.Context, id int64, quota int) error {
	args := m.Called(ctx, id, quota)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateClientBenefitPrice(ctx context.Context, id int64, price int64) error {
	args := m.Called(ctx, id, price)
	return args.Error(0)
}
func (m *MockBenefitRepo) SoftDeleteClientBenefit(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// User Benefit Methods
func (m *MockBenefitRepo) CreateUserBenefit(ctx context.Context, benefit *manage.UserBenefit) error {
	args := m.Called(ctx, benefit)
	return args.Error(0)
}
func (m *MockBenefitRepo) GetUserBenefitByID(ctx context.Context, id int64) (*manage.UserBenefit, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*manage.UserBenefit), args.Error(1)
}
func (m *MockBenefitRepo) ListUserBenefits(ctx context.Context) ([]*manage.UserBenefit, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*manage.UserBenefit), args.Error(1)
}
func (m *MockBenefitRepo) EnableUserBenefit(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockBenefitRepo) DisableUserBenefit(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateUserBenefitName(ctx context.Context, id int64, name string) error {
	args := m.Called(ctx, id, name)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateUserBenefitDescription(ctx context.Context, id int64, description string) error {
	args := m.Called(ctx, id, description)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateUserBenefitQuota(ctx context.Context, id int64, quota int) error {
	args := m.Called(ctx, id, quota)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateUserBenefitValidDays(ctx context.Context, id int64, days int) error {
	args := m.Called(ctx, id, days)
	return args.Error(0)
}
func (m *MockBenefitRepo) UpdateUserBenefitPrice(ctx context.Context, id int64, price int64) error {
	args := m.Called(ctx, id, price)
	return args.Error(0)
}
func (m *MockBenefitRepo) SoftDeleteUserBenefit(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// Tests for ClientBenefit

func TestBenefitService_CreateClientBenefit(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		req := svcReq.ClientBenefitCreateRequest{
			BenefitName:        "BASIC",
			BenefitDescription: "desc",
			BenefitQuota:       10,
			BenefitPrice:       9900,
			Enabled:            true,
		}

		mockRepo.On("CreateClientBenefit", ctx, mock.MatchedBy(func(b *manage.ClientBenefit) bool {
			return b.BenefitName == req.BenefitName &&
				b.BenefitDescription == req.BenefitDescription &&
				b.BenefitQuota == req.BenefitQuota &&
				b.BenefitPrice == req.BenefitPrice &&
				b.Enabled == req.Enabled
		})).Return(nil)

		out, err := service.CreateClientBenefit(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, req.BenefitName, out.BenefitName)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		// Missing Name
		_, err := service.CreateClientBenefit(ctx, svcReq.ClientBenefitCreateRequest{BenefitQuota: 1, BenefitPrice: 1})
		assert.Error(t, err)

		// Invalid Quota
		_, err = service.CreateClientBenefit(ctx, svcReq.ClientBenefitCreateRequest{BenefitName: "n", BenefitQuota: 0, BenefitPrice: 1})
		assert.Error(t, err)

		// Invalid Price
		_, err = service.CreateClientBenefit(ctx, svcReq.ClientBenefitCreateRequest{BenefitName: "n", BenefitQuota: 1, BenefitPrice: -1})
		assert.Error(t, err)
	})

	t.Run("RepoError", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()
		req := svcReq.ClientBenefitCreateRequest{BenefitName: "n", BenefitQuota: 1, BenefitPrice: 1}

		mockRepo.On("CreateClientBenefit", ctx, mock.Anything).Return(errors.New("db fail"))

		_, err := service.CreateClientBenefit(ctx, req)
		assert.Error(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestBenefitService_GetClientBenefitByID(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()
		id := uint(1)

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}, BenefitName: "B1"}, nil)

		out, err := service.GetClientBenefitByID(ctx, id)
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, id, out.ID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("InvalidID", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		_, err := service.GetClientBenefitByID(ctx, 0)
		assert.ErrorIs(t, err, svc.ErrInvalidID)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()
		id := uint(999)

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(nil, gorm.ErrRecordNotFound)

		_, err := service.GetClientBenefitByID(ctx, id)
		assert.ErrorIs(t, err, svc.ErrClientBenefitNotFound)
		mockRepo.AssertExpectations(t)
	})
}

func TestBenefitService_UpdateClientBenefit(t *testing.T) {
	ctx := context.Background()

	t.Run("UpdateName_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		name := "NewName"

		// Mock existence check
		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateClientBenefitName", ctx, int64(id), name).Return(nil)

		err := service.UpdateClientBenefitName(ctx, svcReq.ClientBenefitUpdateNameRequest{ID: id, BenefitName: name})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateName_Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		// Invalid ID
		err := service.UpdateClientBenefitName(ctx, svcReq.ClientBenefitUpdateNameRequest{ID: 0, BenefitName: "n"})
		assert.ErrorIs(t, err, svc.ErrInvalidID)
		// Empty Name
		err = service.UpdateClientBenefitName(ctx, svcReq.ClientBenefitUpdateNameRequest{ID: 1, BenefitName: ""})
		assert.ErrorIs(t, err, svc.ErrEmptyBenefitName)
	})

	t.Run("UpdateName_NotFound", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(nil, gorm.ErrRecordNotFound)

		err := service.UpdateClientBenefitName(ctx, svcReq.ClientBenefitUpdateNameRequest{ID: id, BenefitName: "n"})
		assert.ErrorIs(t, err, svc.ErrClientBenefitNotFound)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateDescription_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		desc := "NewDesc"

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateClientBenefitDescription", ctx, int64(id), desc).Return(nil)

		err := service.UpdateClientBenefitDescription(ctx, svcReq.ClientBenefitUpdateDescriptionRequest{ID: id, BenefitDescription: desc})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateQuota_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		quota := 100

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateClientBenefitQuota", ctx, int64(id), quota).Return(nil)

		err := service.UpdateClientBenefitQuota(ctx, svcReq.ClientBenefitUpdateQuotaRequest{ID: id, BenefitQuota: quota})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateQuota_Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		// Invalid Quota
		err := service.UpdateClientBenefitQuota(ctx, svcReq.ClientBenefitUpdateQuotaRequest{ID: 1, BenefitQuota: 0})
		assert.ErrorIs(t, err, svc.ErrInvalidBenefitQuota)
	})

	t.Run("UpdatePrice_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		price := int64(200)

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateClientBenefitPrice", ctx, int64(id), price).Return(nil)

		err := service.UpdateClientBenefitPrice(ctx, svcReq.ClientBenefitUpdatePriceRequest{ID: id, BenefitPrice: price})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdatePrice_Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		// Invalid Price
		err := service.UpdateClientBenefitPrice(ctx, svcReq.ClientBenefitUpdatePriceRequest{ID: 1, BenefitPrice: -1})
		assert.ErrorIs(t, err, svc.ErrInvalidBenefitPrice)
	})
}

func TestBenefitService_EnableDisableDeleteClientBenefit(t *testing.T) {
	ctx := context.Background()

	t.Run("Enable_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("EnableClientBenefit", ctx, int64(id)).Return(nil)

		err := service.EnableClientBenefit(ctx, svcReq.ClientBenefitIDRequest{ID: id})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Disable_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("DisableClientBenefit", ctx, int64(id)).Return(nil)

		err := service.DisableClientBenefit(ctx, svcReq.ClientBenefitIDRequest{ID: id})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Delete_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)

		mockRepo.On("GetClientBenefitByID", ctx, int64(id)).Return(&manage.ClientBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("SoftDeleteClientBenefit", ctx, int64(id)).Return(nil)

		err := service.DeleteClientBenefit(ctx, svcReq.ClientBenefitIDRequest{ID: id})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestBenefitService_ListClientBenefits(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		benefits := []*manage.ClientBenefit{
			{Model: gorm.Model{ID: 1}, BenefitName: "B1"},
			{Model: gorm.Model{ID: 2}, BenefitName: "B2"},
			{Model: gorm.Model{ID: 3}, BenefitName: "B3"},
		}
		mockRepo.On("ListClientBenefits", ctx).Return(benefits, nil)

		// Page 1, Size 2 -> Should return first 2
		list, total, err := service.ListClientBenefits(ctx, common.Page{Page: 1, PageSize: 2})
		assert.NoError(t, err)
		assert.Equal(t, int64(3), total)
		assert.Len(t, list, 2)
		assert.Equal(t, "B1", list[0].BenefitName)
		assert.Equal(t, "B2", list[1].BenefitName)

		mockRepo.AssertExpectations(t)
	})

	t.Run("Pagination_Overflow", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		benefits := []*manage.ClientBenefit{
			{Model: gorm.Model{ID: 1}},
		}
		mockRepo.On("ListClientBenefits", ctx).Return(benefits, nil)

		// Page 10, Size 10 -> Should return empty
		list, total, err := service.ListClientBenefits(ctx, common.Page{Page: 10, PageSize: 10})
		assert.NoError(t, err)
		assert.Equal(t, int64(1), total)
		assert.Len(t, list, 0)
		mockRepo.AssertExpectations(t)
	})
}

// Tests for UserBenefit

func TestBenefitService_CreateUserBenefit(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		req := svcReq.UserBenefitCreateRequest{
			BenefitName:        "USER_BASIC",
			BenefitDescription: "desc",
			BenefitValidDays:   30,
			BenefitQuota:       5,
			BenefitPrice:       500,
			Enabled:            true,
		}

		mockRepo.On("CreateUserBenefit", ctx, mock.MatchedBy(func(b *manage.UserBenefit) bool {
			return b.BenefitName == req.BenefitName &&
				b.BenefitValidDays == req.BenefitValidDays
		})).Return(nil)

		out, err := service.CreateUserBenefit(ctx, req)
		assert.NoError(t, err)
		assert.NotNil(t, out)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		// Missing ValidDays
		_, err := service.CreateUserBenefit(ctx, svcReq.UserBenefitCreateRequest{BenefitName: "n", BenefitQuota: 1, BenefitPrice: 1})
		assert.Error(t, err)
	})
}

func TestBenefitService_GetUserBenefitByID(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()
		id := uint(1)

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}, BenefitName: "UB1"}, nil)

		out, err := service.GetUserBenefitByID(ctx, id)
		assert.NoError(t, err)
		assert.NotNil(t, out)
		assert.Equal(t, id, out.ID)
		mockRepo.AssertExpectations(t)
	})

	t.Run("InvalidID", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		_, err := service.GetUserBenefitByID(ctx, 0)
		assert.ErrorIs(t, err, svc.ErrInvalidID)
	})

	t.Run("NotFound", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()
		id := uint(999)

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(nil, gorm.ErrRecordNotFound)

		_, err := service.GetUserBenefitByID(ctx, id)
		assert.ErrorIs(t, err, svc.ErrUserBenefitNotFound)
		mockRepo.AssertExpectations(t)
	})
}

func TestBenefitService_UpdateUserBenefit(t *testing.T) {
	ctx := context.Background()

	t.Run("UpdateName_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		name := "NewName"

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateUserBenefitName", ctx, int64(id), name).Return(nil)

		err := service.UpdateUserBenefitName(ctx, svcReq.UserBenefitUpdateNameRequest{ID: id, BenefitName: name})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateName_Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		// Invalid ID
		err := service.UpdateUserBenefitName(ctx, svcReq.UserBenefitUpdateNameRequest{ID: 0, BenefitName: "n"})
		assert.ErrorIs(t, err, svc.ErrInvalidID)
		// Empty Name
		err = service.UpdateUserBenefitName(ctx, svcReq.UserBenefitUpdateNameRequest{ID: 1, BenefitName: ""})
		assert.ErrorIs(t, err, svc.ErrEmptyBenefitName)
	})

	t.Run("UpdateDescription_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		desc := "NewDesc"

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateUserBenefitDescription", ctx, int64(id), desc).Return(nil)

		err := service.UpdateUserBenefitDescription(ctx, svcReq.UserBenefitUpdateDescriptionRequest{ID: id, BenefitDescription: desc})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateValidDays_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		days := 60

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateUserBenefitValidDays", ctx, int64(id), days).Return(nil)

		err := service.UpdateUserBenefitValidDays(ctx, svcReq.UserBenefitUpdateValidDaysRequest{ID: id, BenefitValidDays: days})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateValidDays_Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		// Invalid Days
		err := service.UpdateUserBenefitValidDays(ctx, svcReq.UserBenefitUpdateValidDaysRequest{ID: 1, BenefitValidDays: 0})
		assert.ErrorIs(t, err, svc.ErrInvalidBenefitValidDays)
	})

	t.Run("UpdateQuota_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		quota := 10

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateUserBenefitQuota", ctx, int64(id), quota).Return(nil)

		err := service.UpdateUserBenefitQuota(ctx, svcReq.UserBenefitUpdateQuotaRequest{ID: id, BenefitQuota: quota})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdateQuota_Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		// Invalid Quota
		err := service.UpdateUserBenefitQuota(ctx, svcReq.UserBenefitUpdateQuotaRequest{ID: 1, BenefitQuota: 0})
		assert.ErrorIs(t, err, svc.ErrInvalidBenefitQuota)
	})

	t.Run("UpdatePrice_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)
		price := int64(500)

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("UpdateUserBenefitPrice", ctx, int64(id), price).Return(nil)

		err := service.UpdateUserBenefitPrice(ctx, svcReq.UserBenefitUpdatePriceRequest{ID: id, BenefitPrice: price})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("UpdatePrice_Validation", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		// Invalid Price
		err := service.UpdateUserBenefitPrice(ctx, svcReq.UserBenefitUpdatePriceRequest{ID: 1, BenefitPrice: -1})
		assert.ErrorIs(t, err, svc.ErrInvalidBenefitPrice)
	})
}

func TestBenefitService_EnableDisableDeleteUserBenefit(t *testing.T) {
	ctx := context.Background()

	t.Run("Enable_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("EnableUserBenefit", ctx, int64(id)).Return(nil)

		err := service.EnableUserBenefit(ctx, svcReq.UserBenefitIDRequest{ID: id})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Disable_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("DisableUserBenefit", ctx, int64(id)).Return(nil)

		err := service.DisableUserBenefit(ctx, svcReq.UserBenefitIDRequest{ID: id})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Delete_Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		id := uint(1)

		mockRepo.On("GetUserBenefitByID", ctx, int64(id)).Return(&manage.UserBenefit{Model: gorm.Model{ID: id}}, nil)
		mockRepo.On("SoftDeleteUserBenefit", ctx, int64(id)).Return(nil)

		err := service.DeleteUserBenefit(ctx, svcReq.UserBenefitIDRequest{ID: id})
		assert.NoError(t, err)
		mockRepo.AssertExpectations(t)
	})
}

func TestBenefitService_ListUserBenefits(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		benefits := []*manage.UserBenefit{
			{Model: gorm.Model{ID: 1}, BenefitName: "UB1"},
			{Model: gorm.Model{ID: 2}, BenefitName: "UB2"},
		}
		mockRepo.On("ListUserBenefits", ctx).Return(benefits, nil)

		list, total, err := service.ListUserBenefits(ctx, common.Page{Page: 1, PageSize: 10})
		assert.NoError(t, err)
		assert.Equal(t, int64(2), total)
		assert.Len(t, list, 2)

		mockRepo.AssertExpectations(t)
	})

	t.Run("Pagination_Overflow", func(t *testing.T) {
		mockRepo := new(MockBenefitRepo)
		service := svc.NewBenefitService(mockRepo, nil, nil)
		ctx := context.Background()

		benefits := []*manage.UserBenefit{
			{Model: gorm.Model{ID: 1}},
		}
		mockRepo.On("ListUserBenefits", ctx).Return(benefits, nil)

		// Page 10, Size 10 -> Should return empty
		list, total, err := service.ListUserBenefits(ctx, common.Page{Page: 10, PageSize: 10})
		assert.NoError(t, err)
		assert.Equal(t, int64(1), total)
		assert.Len(t, list, 0)
		mockRepo.AssertExpectations(t)
	})
}
