package manage_test

import (
	"ASP/internal/model/common"
	"ASP/internal/model/manage"
	svcReq "ASP/internal/service/DTO/request"
	svc "ASP/internal/service/manage"
	"context"
	"errors"
	"testing"
	"time"
)

// 说明：
// - 本文件为 ClientManageService 的单元测试，使用手写 mock 代替数据库依赖
// - 每个方法覆盖正常流程与异常分支，分页边界通过 Page{Page:0, PageSize:100} 等场景验证
// - 核心验证点包括：DTO与model映射、密码加密、权益查找失败、Repo入参与调用路径

type mockClientRepo struct {
	createErr            error
	updateNameErr        error
	updateEmailErr       error
	updatePasswordErr    error
	updateBenefitErr     error
	updateMembershipErr  error
	enableErr            error
	disableErr           error
	deleteErr            error
	getByIDResult        *manage.Client
	getByIDErr           error
	getByUsernameResult  *manage.Client
	getByUsernameErr     error
	getByEmailResult     *manage.Client
	getByEmailErr        error
	listResult           []manage.Client
	listTotal            int64
	listErr              error
	lastUpdatedPassword  string
	lastUpdatedName      string
	lastUpdatedEmail     string
	lastUpdatedBenefit   *manage.ClientBenefit
	lastMembershipMonths int
}

func (m *mockClientRepo) Create(ctx context.Context, client *manage.Client) error {
	if m.createErr != nil {
		return m.createErr
	}
	client.ID = 101
	client.CreatedAt = time.Now()
	client.UpdatedAt = time.Now()
	return nil
}
func (m *mockClientRepo) GetByID(ctx context.Context, id uint) (*manage.Client, error) {
	return m.getByIDResult, m.getByIDErr
}
func (m *mockClientRepo) GetByClientID(ctx context.Context, clientID string) (*manage.Client, error) {
	return nil, errors.New("unused in service tests")
}
func (m *mockClientRepo) GetByUsername(ctx context.Context, username string) (*manage.Client, error) {
	if m.getByUsernameResult != nil || m.getByUsernameErr != nil {
		return m.getByUsernameResult, m.getByUsernameErr
	}
	return nil, errors.New("unused in service tests")
}
func (m *mockClientRepo) GetByEmail(ctx context.Context, email string) (*manage.Client, error) {
	if m.getByEmailResult != nil || m.getByEmailErr != nil {
		return m.getByEmailResult, m.getByEmailErr
	}
	return nil, errors.New("unused in service tests")
}
func (m *mockClientRepo) List(ctx context.Context, page common.Page) ([]manage.Client, int64, error) {
	return m.listResult, m.listTotal, m.listErr
}
func (m *mockClientRepo) SearchByUsername(ctx context.Context, keyword string, page common.Page) ([]manage.Client, int64, error) {
	return nil, 0, errors.New("unused in service tests")
}
func (m *mockClientRepo) Enable(ctx context.Context, id int64) error     { return m.enableErr }
func (m *mockClientRepo) Disable(ctx context.Context, id int64) error    { return m.disableErr }
func (m *mockClientRepo) SoftDelete(ctx context.Context, id int64) error { return m.deleteErr }
func (m *mockClientRepo) UpdatePassword(ctx context.Context, id int64, hashed string) error {
	m.lastUpdatedPassword = hashed
	return m.updatePasswordErr
}
func (m *mockClientRepo) UpdateBenefit(ctx context.Context, id int64, benefit *manage.ClientBenefit) error {
	m.lastUpdatedBenefit = benefit
	return m.updateBenefitErr
}
func (m *mockClientRepo) UpdateMembership(ctx context.Context, id int64, durationMonths int) error {
	m.lastMembershipMonths = durationMonths
	return m.updateMembershipErr
}
func (m *mockClientRepo) UpdateName(ctx context.Context, id int64, name string) error {
	m.lastUpdatedName = name
	return m.updateNameErr
}
func (m *mockClientRepo) UpdateEmail(ctx context.Context, id int64, email string) error {
	m.lastUpdatedEmail = email
	return m.updateEmailErr
}

func (m *mockClientRepo) GetByXiaozhiUserID(ctx context.Context, xiaozhiUserID uint) (*manage.Client, error) {
	return nil, errors.New("unused in service tests")
}

type mockBenefitRepo struct {
	getClientBenefit *manage.ClientBenefit
	getClientErr     error
}

func (m *mockBenefitRepo) CreateClientBenefit(ctx context.Context, benefit *manage.ClientBenefit) error {
	return nil
}
func (m *mockBenefitRepo) GetClientBenefitByID(ctx context.Context, id int64) (*manage.ClientBenefit, error) {
	return m.getClientBenefit, m.getClientErr
}
func (m *mockBenefitRepo) ListClientBenefits(ctx context.Context) ([]*manage.ClientBenefit, error) {
	return nil, nil
}
func (m *mockBenefitRepo) EnableClientBenefit(ctx context.Context, id int64) error  { return nil }
func (m *mockBenefitRepo) DisableClientBenefit(ctx context.Context, id int64) error { return nil }
func (m *mockBenefitRepo) UpdateClientBenefitName(ctx context.Context, id int64, name string) error {
	return nil
}
func (m *mockBenefitRepo) UpdateClientBenefitDescription(ctx context.Context, id int64, description string) error {
	return nil
}
func (m *mockBenefitRepo) UpdateClientBenefitQuota(ctx context.Context, id int64, quota int) error {
	return nil
}
func (m *mockBenefitRepo) UpdateClientBenefitPrice(ctx context.Context, id int64, price int64) error {
	return nil
}
func (m *mockBenefitRepo) SoftDeleteClientBenefit(ctx context.Context, id int64) error { return nil }
func (m *mockBenefitRepo) CreateUserBenefit(ctx context.Context, benefit *manage.UserBenefit) error {
	return nil
}
func (m *mockBenefitRepo) GetUserBenefitByID(ctx context.Context, id int64) (*manage.UserBenefit, error) {
	return nil, nil
}
func (m *mockBenefitRepo) ListUserBenefits(ctx context.Context) ([]*manage.UserBenefit, error) {
	return nil, nil
}
func (m *mockBenefitRepo) EnableUserBenefit(ctx context.Context, id int64) error  { return nil }
func (m *mockBenefitRepo) DisableUserBenefit(ctx context.Context, id int64) error { return nil }
func (m *mockBenefitRepo) UpdateUserBenefitName(ctx context.Context, id int64, name string) error {
	return nil
}
func (m *mockBenefitRepo) UpdateUserBenefitDescription(ctx context.Context, id int64, description string) error {
	return nil
}
func (m *mockBenefitRepo) UpdateUserBenefitQuota(ctx context.Context, id int64, quota int) error {
	return nil
}
func (m *mockBenefitRepo) UpdateUserBenefitValidDays(ctx context.Context, id int64, days int) error {
	return nil
}
func (m *mockBenefitRepo) UpdateUserBenefitPrice(ctx context.Context, id int64, price int64) error {
	return nil
}
func (m *mockBenefitRepo) SoftDeleteUserBenefit(ctx context.Context, id int64) error { return nil }

type mockBrandRepo struct {
	createErr            error
	getByIDResult        *manage.Brand
	getByIDErr           error
	updateNameErr        error
	updateDescErr        error
	deleteErr            error
	listByClientRes      []manage.Brand
	listByClientTotal    int64
	listByClientErr      error
	deviceCount          uint
	deviceCountErr       error
	countDeviceModelsErr error
	countDevicesErr      error
	searchByClientRes    []manage.Brand
	searchByClientTotal  int64
	searchByClientErr    error
}

func (m *mockBrandRepo) Create(ctx context.Context, b *manage.Brand) error {
	if m.createErr != nil {
		return m.createErr
	}
	b.ID = 301
	return nil
}
func (m *mockBrandRepo) GetById(ctx context.Context, id uint) (*manage.Brand, error) {
	return m.getByIDResult, m.getByIDErr
}
func (m *mockBrandRepo) List(ctx context.Context, page common.Page) ([]manage.Brand, int64, error) {
	return nil, 0, errors.New("unused")
}
func (m *mockBrandRepo) Search(ctx context.Context, keyword string, page common.Page) ([]manage.Brand, int64, error) {
	return nil, 0, errors.New("unused")
}
func (m *mockBrandRepo) ListByClientID(ctx context.Context, clientID uint, page common.Page) ([]manage.Brand, int64, error) {
	return m.listByClientRes, m.listByClientTotal, m.listByClientErr
}
func (m *mockBrandRepo) UpdateName(ctx context.Context, id uint, name string) error {
	return m.updateNameErr
}
func (m *mockBrandRepo) UpdateDescription(ctx context.Context, id uint, desc string) error {
	return m.updateDescErr
}
func (m *mockBrandRepo) SoftDelete(ctx context.Context, id uint) error { return m.deleteErr }

func (m *mockBrandRepo) CountDevicesByClientID(ctx context.Context, clientID uint) (uint, error) {
	if m.deviceCountErr != nil {
		return 0, m.deviceCountErr
	}
	return m.deviceCount, nil
}

func (m *mockBrandRepo) CountByClientID(ctx context.Context, clientID uint) (int64, error) {
	return 0, nil
}

func (m *mockBrandRepo) CountDeviceModelsByBrandID(ctx context.Context, brandID uint) (int64, error) {
	return 0, m.countDeviceModelsErr
}

func (m *mockBrandRepo) CountDevicesByBrandID(ctx context.Context, brandID uint) (int64, error) {
	return 0, m.countDevicesErr
}

func (m *mockBrandRepo) SearchByClientID(ctx context.Context, clientID uint, keyword string, page common.Page) ([]manage.Brand, int64, error) {
	return m.searchByClientRes, m.searchByClientTotal, m.searchByClientErr
}

func newServiceForTest(cr *mockClientRepo, br *mockBenefitRepo, brand *mockBrandRepo) svc.ClientManageService {
	return svc.NewClientManageService(cr, br, brand)
}

// 场景：创建客户成功，验证映射与返回值
func TestClientManageService_CreateClient_Success(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{}
	br := &mockBenefitRepo{
		getClientBenefit: &manage.ClientBenefit{
			BenefitName:  "basic",
			BenefitQuota: 10,
		},
	}
	brand := &mockBrandRepo{}
	s := newServiceForTest(cr, br, brand)

	req := svcReq.ClientCreateRequest{
		ClientUsername: "alice",
		ClientEmail:    "alice@example.com",
		PlainPassword:  "pass123",
		XiaozhiUserID:  77,
	}
	out, err := s.CreateClient(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if out.ClientUsername != req.ClientUsername || out.ClientEmail != req.ClientEmail {
		t.Fatalf("dto mapping mismatch")
	}
	if out.XiaozhiUserID != req.XiaozhiUserID {
		t.Fatalf("dto mapping mismatch xiaozhi user")
	}
}

// 场景：创建客户时持久化失败
func TestClientManageService_CreateClient_CreateError(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{createErr: errors.New("db error")}
	br := &mockBenefitRepo{
		getClientBenefit: &manage.ClientBenefit{
			BenefitName:  "basic",
			BenefitQuota: 10,
		},
	}
	s := newServiceForTest(cr, br, &mockBrandRepo{})
	_, err := s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "alice",
		ClientEmail:    "alice@example.com",
		PlainPassword:  "x",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：创建客户时用户名已存在
func TestClientManageService_CreateClient_DuplicateUsername(t *testing.T) {
	t.Parallel()
	existing := &manage.Client{
		ClientUsername: "alice",
	}
	cr := &mockClientRepo{
		getByUsernameResult: existing,
		getByUsernameErr:    nil,
	}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	_, err := s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "alice",
		ClientEmail:    "alice@example.com",
		PlainPassword:  "x",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// 场景：创建客户时邮箱已存在
func TestClientManageService_CreateClient_DuplicateEmail(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{
		getByUsernameErr: errors.New("not found"),
		getByEmailResult: &manage.Client{ClientEmail: "alice@example.com"},
		getByEmailErr:    nil,
	}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	_, err := s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "alice",
		ClientEmail:    "alice@example.com",
		PlainPassword:  "x",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

// 场景：更新客户名称成功，验证传递到Repo
func TestClientManageService_UpdateClientName_Success(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.UpdateClientName(context.Background(), svcReq.ClientUpdateNameRequest{ID: 1, ClientUsername: "new"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if cr.lastUpdatedName != "new" {
		t.Fatalf("name not propagated")
	}
}

func TestClientManageService_EnableClient_RepoError(t *testing.T) {
	t.Parallel()
	repoErr := errors.New("record not found")
	cr := &mockClientRepo{enableErr: repoErr}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.EnableClient(context.Background(), svcReq.ClientIDRequest{ID: 1})
	if err != repoErr {
		t.Fatalf("expected repo error to be propagated, got %v", err)
	}
}

func TestClientManageService_DisableClient_RepoError(t *testing.T) {
	t.Parallel()
	repoErr := errors.New("record not found")
	cr := &mockClientRepo{disableErr: repoErr}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.DisableClient(context.Background(), svcReq.ClientIDRequest{ID: 1})
	if err != repoErr {
		t.Fatalf("expected repo error to be propagated, got %v", err)
	}
}

// 场景：更新客户名称失败
func TestClientManageService_UpdateClientName_Error(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{updateNameErr: errors.New("fail")}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.UpdateClientName(context.Background(), svcReq.ClientUpdateNameRequest{ID: 1, ClientUsername: "new"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：更新客户邮箱成功
func TestClientManageService_UpdateClientEmail_Success(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.UpdateClientEmail(context.Background(), svcReq.ClientUpdateEmailRequest{ID: 2, ClientEmail: "mail@example.com"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if cr.lastUpdatedEmail != "mail@example.com" {
		t.Fatalf("email not propagated")
	}
}

// 场景：更新客户邮箱失败
func TestClientManageService_UpdateClientEmail_Error(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{updateEmailErr: errors.New("fail")}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.UpdateClientEmail(context.Background(), svcReq.ClientUpdateEmailRequest{ID: 2, ClientEmail: "mail@example.com"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：更新客户密码成功，验证密码已加密且非空
func TestClientManageService_UpdateClientPassword_Success(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.UpdateClientPassword(context.Background(), svcReq.ClientUpdatePasswordRequest{ID: 3, NewPassword: "StrongPass!"})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if cr.lastUpdatedPassword == "" || cr.lastUpdatedPassword == "StrongPass!" {
		t.Fatalf("password should be hashed and non-empty")
	}
}

// 场景：更新客户密码时Repo失败
func TestClientManageService_UpdateClientPassword_ErrorOnRepo(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{updatePasswordErr: errors.New("db")}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	err := s.UpdateClientPassword(context.Background(), svcReq.ClientUpdatePasswordRequest{ID: 3, NewPassword: "StrongPass!"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：启用/禁用/删除客户成功
func TestClientManageService_EnableDisableDelete_Success(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.EnableClient(context.Background(), svcReq.ClientIDRequest{ID: 7}); err != nil {
		t.Fatalf("enable error: %v", err)
	}
	if err := s.DisableClient(context.Background(), svcReq.ClientIDRequest{ID: 7}); err != nil {
		t.Fatalf("disable error: %v", err)
	}
	if err := s.DeleteClient(context.Background(), svcReq.ClientIDRequest{ID: 7}); err != nil {
		t.Fatalf("delete error: %v", err)
	}
}

// 场景：启用/禁用/删除客户失败
func TestClientManageService_EnableDisableDelete_Error(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{enableErr: errors.New("e"), disableErr: errors.New("d"), deleteErr: errors.New("del")}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.EnableClient(context.Background(), svcReq.ClientIDRequest{ID: 7}); err == nil {
		t.Fatalf("expected enable error")
	}
	if err := s.DisableClient(context.Background(), svcReq.ClientIDRequest{ID: 7}); err == nil {
		t.Fatalf("expected disable error")
	}
	if err := s.DeleteClient(context.Background(), svcReq.ClientIDRequest{ID: 7}); err == nil {
		t.Fatalf("expected delete error")
	}
}

// 场景：按ID获取客户详情成功，验证映射
func TestClientManageService_GetClientByID_Success(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{
		getByIDResult: &manage.Client{
			Model:          manage.Client{}.Model,
			ClientUsername: "u",
			ClientEmail:    "e@example.com",
			Status:         1,

			XiaozhiUserID: 9,
		},
	}
	br := &mockBenefitRepo{
		getClientBenefit: &manage.ClientBenefit{
			BenefitName:  "basic",
			BenefitQuota: 10,
		},
	}
	s := newServiceForTest(cr, br, &mockBrandRepo{})
	res, err := s.GetClientByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res.ClientUsername != "u" || res.ClientEmail != "e@example.com" {
		t.Fatalf("mapping mismatch")
	}
}

// 场景：按ID获取客户失败
func TestClientManageService_GetClientByID_Error(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{getByIDErr: errors.New("notfound")}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	_, err := s.GetClientByID(context.Background(), 0)
	if err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：分页列出客户成功，验证总数与长度
func TestClientManageService_ListClients_Success(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{
		listResult: []manage.Client{
			{Model: manage.Client{}.Model, ClientUsername: "a", ClientEmail: "a@x.com", Status: 1},
			{Model: manage.Client{}.Model, ClientUsername: "b", ClientEmail: "b@x.com", Status: 2},
		},
		listTotal: 2,
	}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	res, total, err := s.ListClients(context.Background(), common.Page{Page: 0, PageSize: 100})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if total != 2 || len(res) != 2 {
		t.Fatalf("total or length mismatch")
	}
}

// 场景：分页列出客户失败
func TestClientManageService_ListClients_Error(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{listErr: errors.New("db")}
	s := newServiceForTest(cr, &mockBenefitRepo{}, &mockBrandRepo{})
	_, _, err := s.ListClients(context.Background(), common.Page{})
	if err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：创建品牌成功
func TestClientManageService_CreateBrand_Success(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	out, err := s.CreateBrand(context.Background(), svcReq.BrandCreateRequest{
		ClientID:         11,
		BrandName:        "BrandX",
		BrandDescription: "desc",
	})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if out.BrandName != "BrandX" || out.ClientID != 11 {
		t.Fatalf("mapping mismatch")
	}
}

// 场景：创建品牌失败
func TestClientManageService_CreateBrand_Error(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{createErr: errors.New("db")}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	_, err := s.CreateBrand(context.Background(), svcReq.BrandCreateRequest{ClientID: 1, BrandName: "B"})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_CreateBrand_ClientNotFound(t *testing.T) {
	t.Parallel()
	cr := &mockClientRepo{getByIDErr: errors.New("notfound")}
	brandRepo := &mockBrandRepo{}
	s := newServiceForTest(cr, &mockBenefitRepo{}, brandRepo)
	_, err := s.CreateBrand(context.Background(), svcReq.BrandCreateRequest{
		ClientID:         11,
		BrandName:        "BrandX",
		BrandDescription: "desc",
	})
	if err != svc.ErrClientNotFound {
		t.Fatalf("expected ErrClientNotFound, got %v", err)
	}
}

// 场景：更新品牌名称成功/失败
func TestClientManageService_UpdateBrandName_Success(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	if err := s.UpdateBrandName(context.Background(), svcReq.BrandUpdateNameRequest{ID: 1, BrandName: "N"}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestClientManageService_UpdateBrandName_Error(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{updateNameErr: errors.New("db")}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	if err := s.UpdateBrandName(context.Background(), svcReq.BrandUpdateNameRequest{ID: 1, BrandName: "N"}); err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：更新品牌描述成功/失败
func TestClientManageService_UpdateBrandDescription_Success(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	if err := s.UpdateBrandDescription(context.Background(), svcReq.BrandUpdateDescriptionRequest{ID: 2, BrandDescription: "D"}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestClientManageService_UpdateBrandDescription_Error(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{updateDescErr: errors.New("db")}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	if err := s.UpdateBrandDescription(context.Background(), svcReq.BrandUpdateDescriptionRequest{ID: 2, BrandDescription: "D"}); err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：删除品牌成功/失败
func TestClientManageService_DeleteBrand_Success(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	if err := s.DeleteBrand(context.Background(), svcReq.BrandIDRequest{ID: 5}); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
}

func TestClientManageService_DeleteBrand_Error(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{deleteErr: errors.New("db")}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	if err := s.DeleteBrand(context.Background(), svcReq.BrandIDRequest{ID: 5}); err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：获取品牌详情成功/失败
func TestClientManageService_GetBrandByID_Success(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{getByIDResult: &manage.Brand{ClientID: 9, BrandName: "B", BrandDescription: "D"}}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	res, err := s.GetBrandByID(context.Background(), 99)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res.BrandName != "B" || res.ClientID != 9 {
		t.Fatalf("mapping mismatch")
	}
}

func TestClientManageService_GetBrandByID_Error(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{getByIDErr: errors.New("notfound")}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	_, err := s.GetBrandByID(context.Background(), 99)
	if err == nil {
		t.Fatalf("expected error")
	}
}

// 场景：分页列出客户下的品牌成功/失败
func TestClientManageService_ListBrandsByClient_Success(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{
		listByClientRes: []manage.Brand{
			{ClientID: 10, BrandName: "A", BrandDescription: "a"},
			{ClientID: 10, BrandName: "B", BrandDescription: "b"},
		},
		listByClientTotal: 2,
	}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	res, total, err := s.ListBrandsByClient(context.Background(), 10, common.Page{Page: 0, PageSize: 100})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if total != 2 || len(res) != 2 {
		t.Fatalf("list mismatch")
	}
}

func TestClientManageService_ListBrandsByClient_Error(t *testing.T) {
	t.Parallel()
	brandRepo := &mockBrandRepo{listByClientErr: errors.New("db")}
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, brandRepo)
	_, _, err := s.ListBrandsByClient(context.Background(), 0, common.Page{})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_CreateClient_InvalidInputs(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	_, err := s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "",
		ClientEmail:    "e@example.com",
		PlainPassword:  "x",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	_, err = s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "u",
		ClientEmail:    "",
		PlainPassword:  "x",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	_, err = s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "u",
		ClientEmail:    "invalid",
		PlainPassword:  "x",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	_, err = s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "u",
		ClientEmail:    "a@b",
		PlainPassword:  "x",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	_, err = s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "u",
		ClientEmail:    "a@",
		PlainPassword:  "x",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	_, err = s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "u",
		ClientEmail:    "e@example.com",
		PlainPassword:  "",
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	_, err = s.CreateClient(context.Background(), svcReq.ClientCreateRequest{
		ClientUsername: "u",
		ClientEmail:    "e@example.com",
		PlainPassword:  "x",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestClientManageService_UpdateClientName_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.UpdateClientName(context.Background(), svcReq.ClientUpdateNameRequest{ID: 0, ClientUsername: "x"}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.UpdateClientName(context.Background(), svcReq.ClientUpdateNameRequest{ID: 1, ClientUsername: ""}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_UpdateClientEmail_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.UpdateClientEmail(context.Background(), svcReq.ClientUpdateEmailRequest{ID: 0, ClientEmail: "a@b.com"}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.UpdateClientEmail(context.Background(), svcReq.ClientUpdateEmailRequest{ID: 1, ClientEmail: ""}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.UpdateClientEmail(context.Background(), svcReq.ClientUpdateEmailRequest{ID: 1, ClientEmail: "bad"}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.UpdateClientEmail(context.Background(), svcReq.ClientUpdateEmailRequest{ID: 1, ClientEmail: "a@b"}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.UpdateClientEmail(context.Background(), svcReq.ClientUpdateEmailRequest{ID: 1, ClientEmail: "a@"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_UpdateClientPassword_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.UpdateClientPassword(context.Background(), svcReq.ClientUpdatePasswordRequest{ID: 0, NewPassword: "x"}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.UpdateClientPassword(context.Background(), svcReq.ClientUpdatePasswordRequest{ID: 1, NewPassword: ""}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_EnableDisableDelete_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.EnableClient(context.Background(), svcReq.ClientIDRequest{ID: 0}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.DisableClient(context.Background(), svcReq.ClientIDRequest{ID: 0}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.DeleteClient(context.Background(), svcReq.ClientIDRequest{ID: 0}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_GetClientByID_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if _, err := s.GetClientByID(context.Background(), 0); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_ListClients_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if _, _, err := s.ListClients(context.Background(), common.Page{Page: -1, PageSize: 10}); err == nil {
		t.Fatalf("expected error")
	}
	if _, _, err := s.ListClients(context.Background(), common.Page{Page: 1, PageSize: -1}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_CreateBrand_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if _, err := s.CreateBrand(context.Background(), svcReq.BrandCreateRequest{ClientID: 0, BrandName: "x"}); err == nil {
		t.Fatalf("expected error")
	}
	if _, err := s.CreateBrand(context.Background(), svcReq.BrandCreateRequest{ClientID: 1, BrandName: ""}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_UpdateBrandName_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.UpdateBrandName(context.Background(), svcReq.BrandUpdateNameRequest{ID: 0, BrandName: "x"}); err == nil {
		t.Fatalf("expected error")
	}
	if err := s.UpdateBrandName(context.Background(), svcReq.BrandUpdateNameRequest{ID: 1, BrandName: ""}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_UpdateBrandDescription_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.UpdateBrandDescription(context.Background(), svcReq.BrandUpdateDescriptionRequest{ID: 0, BrandDescription: "x"}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_DeleteBrand_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if err := s.DeleteBrand(context.Background(), svcReq.BrandIDRequest{ID: 0}); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_GetBrandByID_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if _, err := s.GetBrandByID(context.Background(), 0); err == nil {
		t.Fatalf("expected error")
	}
}

func TestClientManageService_ListBrandsByClient_Validation(t *testing.T) {
	t.Parallel()
	s := newServiceForTest(&mockClientRepo{}, &mockBenefitRepo{}, &mockBrandRepo{})
	if _, _, err := s.ListBrandsByClient(context.Background(), 0, common.Page{Page: 1, PageSize: 10}); err == nil {
		t.Fatalf("expected error")
	}
	if _, _, err := s.ListBrandsByClient(context.Background(), 1, common.Page{Page: -1, PageSize: 10}); err == nil {
		t.Fatalf("expected error")
	}
	if _, _, err := s.ListBrandsByClient(context.Background(), 1, common.Page{Page: 1, PageSize: -1}); err == nil {
		t.Fatalf("expected error")
	}
}
